package fsthumbnail

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"io"

	webpconfig "golang.org/x/image/webp"
)

const imageMetadataLimit = 128 << 10

var errInvalidImageMetadata = errors.New("invalid or oversized image metadata")

// ImageDimensions returns the width and height used for the image preview.
// It reads at most imageMetadataLimit bytes and skips pixel chunks where possible.
func ImageDimensions(mimeType string, source io.ReadSeeker) (int, int, error) {
	header := &io.LimitedReader{R: source, N: imageMetadataLimit}
	var config image.Config
	var err error
	orientation := 1
	switch mimeType {
	case "image/jpeg":
		config, orientation, err = jpegDisplayMetadata(source, header)
	case "image/png":
		config, err = thumbnailImageConfig(mimeType, header)
		if err == nil {
			orientation, err = pngOrientation(source, header)
		}
	case "image/webp":
		config, err = webpconfig.DecodeConfig(header)
		if err == nil {
			orientation, err = webpOrientation(source, header)
		}
	case "image/avif":
		config, err = avifImageConfig(source, header)
	case "image/svg+xml":
		config, err = svgImageConfig(header)
	default:
		config, err = thumbnailImageConfig(mimeType, header)
	}
	if err != nil {
		return 0, 0, err
	}
	if config.Width <= 0 || config.Height <= 0 {
		return 0, 0, errors.New("invalid image dimensions")
	}
	if orientation >= 5 {
		return config.Height, config.Width, nil
	}
	return config.Width, config.Height, nil
}

func pngOrientation(source io.ReadSeeker, header *io.LimitedReader) (int, error) {
	if _, err := source.Seek(8, io.SeekStart); err != nil {
		return 1, err
	}
	for {
		var chunk [8]byte
		if _, err := io.ReadFull(header, chunk[:]); err != nil {
			return 1, err
		}
		size := int64(binary.BigEndian.Uint32(chunk[:4]))
		switch string(chunk[4:]) {
		case "IDAT", "IEND":
			return 1, nil
		case "eXIf":
			if size > header.N {
				return 1, errInvalidImageMetadata
			}
			exif := make([]byte, size)
			if _, err := io.ReadFull(header, exif); err != nil {
				return 1, err
			}
			return max(1, tiffOrientation(exif)), nil
		}
		if _, err := source.Seek(size+4, io.SeekCurrent); err != nil {
			return 1, err
		}
	}
}

func jpegDisplayMetadata(source io.ReadSeeker, header *io.LimitedReader) (image.Config, int, error) {
	var config image.Config
	var field [6]byte
	if _, err := io.ReadFull(header, field[:2]); err != nil || field[0] != 0xff || field[1] != 0xd8 {
		return config, 1, errors.New("invalid JPEG SOI marker")
	}
	orientation := 0
	for {
		// JPEG allows fill bytes between markers. Stop at SOS before the scan data.
		if _, err := io.ReadFull(header, field[:2]); err != nil {
			return config, 1, err
		}
		if field[0] != 0xff {
			return config, 1, errors.New("invalid JPEG marker")
		}
		for field[1] == 0xff {
			if _, err := io.ReadFull(header, field[1:2]); err != nil {
				return config, 1, err
			}
		}
		marker := field[1]
		if marker == 0xda || marker == 0xd9 {
			return config, max(1, orientation), nil
		}
		if marker == 0x01 || (marker >= 0xd0 && marker <= 0xd7) {
			continue
		}
		if _, err := io.ReadFull(header, field[:2]); err != nil {
			return config, 1, err
		}
		size := int64(binary.BigEndian.Uint16(field[:2])) - 2
		if size < 0 {
			return config, 1, errors.New("invalid JPEG segment size")
		}
		switch {
		case marker == 0xc0 || marker == 0xc1 || marker == 0xc2:
			if size < 6 {
				return config, 1, errors.New("invalid JPEG frame header")
			}
			if _, err := io.ReadFull(header, field[:6]); err != nil {
				return config, 1, err
			}
			config.Height = int(binary.BigEndian.Uint16(field[1:3]))
			config.Width = int(binary.BigEndian.Uint16(field[3:5]))
			size -= 6
		case marker == 0xe1 && size >= 6 && orientation == 0:
			if _, err := io.ReadFull(header, field[:6]); err != nil {
				return config, 1, err
			}
			size -= 6
			if string(field[:6]) == "Exif\x00\x00" {
				if size > header.N {
					return config, 1, errors.New("JPEG orientation exceeds image metadata limit")
				}
				exif := make([]byte, size)
				if _, err := io.ReadFull(header, exif); err != nil {
					return config, 1, err
				}
				orientation = tiffOrientation(exif)
				size = 0
			}
		}
		if config.Width > 0 && config.Height > 0 && orientation > 0 {
			return config, orientation, nil
		}
		if _, err := source.Seek(size, io.SeekCurrent); err != nil {
			return config, 1, err
		}
	}
}

func webpOrientation(source io.ReadSeeker, header *io.LimitedReader) (int, error) {
	// Extended WebP advertises EXIF in VP8X. EXIF may follow the image data.
	if _, err := source.Seek(12, io.SeekStart); err != nil {
		return 0, err
	}
	var chunk [8]byte
	if _, err := io.ReadFull(header, chunk[:]); err != nil {
		return 0, err
	}
	if string(chunk[:4]) != "VP8X" {
		return 1, nil
	}
	var flags [1]byte
	if _, err := io.ReadFull(header, flags[:]); err != nil {
		return 0, err
	}
	if flags[0]&(1<<3) == 0 {
		return 1, nil
	}
	if _, err := source.Seek(30, io.SeekStart); err != nil {
		return 0, err
	}
	for {
		if _, err := io.ReadFull(header, chunk[:]); err != nil {
			return 0, err
		}
		size := int64(binary.LittleEndian.Uint32(chunk[4:]))
		if string(chunk[:4]) == "EXIF" {
			if size > header.N {
				return 0, errors.New("WebP orientation exceeds image metadata limit")
			}
			data := make([]byte, size)
			if _, err := io.ReadFull(header, data); err != nil {
				return 0, err
			}
			return tiffOrientation(bytes.TrimPrefix(data, []byte("Exif\x00\x00"))), nil
		}
		if _, err := source.Seek(size+size%2, io.SeekCurrent); err != nil {
			return 0, err
		}
	}
}
