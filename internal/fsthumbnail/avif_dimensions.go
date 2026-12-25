package fsthumbnail

import (
	"bytes"
	"encoding/binary"
	"image"
	"io"
	"iter"
)

func avifImageConfig(source io.ReadSeeker, header *io.LimitedReader) (image.Config, error) {
	// The decoder needs the file type and item metadata to get coded dimensions.
	// Skip the media boxes without reading their payloads.
	var fileType, metadata []byte
	for len(fileType) == 0 || len(metadata) == 0 {
		var box [16]byte
		if _, err := io.ReadFull(header, box[:8]); err != nil {
			return image.Config{}, err
		}
		size := uint64(binary.BigEndian.Uint32(box[:4]))
		headerSize := 8
		if size == 1 {
			headerSize = 16
			if _, err := io.ReadFull(header, box[8:]); err != nil {
				return image.Config{}, err
			}
			size = binary.BigEndian.Uint64(box[8:])
		}
		if size < uint64(headerSize) || size > 1<<63-1 {
			return image.Config{}, errInvalidImageMetadata
		}
		payloadSize := int64(size) - int64(headerSize)
		kind := string(box[4:8])
		if kind != "ftyp" && kind != "meta" {
			if _, err := source.Seek(payloadSize, io.SeekCurrent); err != nil {
				return image.Config{}, err
			}
			continue
		}
		if payloadSize > header.N {
			return image.Config{}, errInvalidImageMetadata
		}
		data := append([]byte{}, box[:headerSize]...)
		data = append(data, make([]byte, payloadSize)...)
		if _, err := io.ReadFull(header, data[headerSize:]); err != nil {
			return image.Config{}, err
		}
		if kind == "ftyp" {
			fileType = data
		} else {
			metadata = data
		}
	}
	config, err := thumbnailImageConfig("image/avif", bytes.NewReader(append(fileType, metadata...)))
	if err != nil {
		return image.Config{}, err
	}
	for box := range avifBoxes(metadata) {
		return avifDisplayConfig(config, box.payload), nil
	}
	return image.Config{}, errInvalidImageMetadata
}

type avifBox struct {
	kind    string
	payload []byte
}

// avifBoxes iterates item metadata already validated by the decoder.
func avifBoxes(data []byte) iter.Seq[avifBox] {
	return func(yield func(avifBox) bool) {
		for len(data) >= 8 {
			size := uint64(binary.BigEndian.Uint32(data[:4]))
			headerSize := 8
			switch {
			case size == 0:
				size = uint64(len(data))
			case size == 1 && len(data) >= 16:
				headerSize = 16
				size = binary.BigEndian.Uint64(data[8:16])
			}
			if size < uint64(headerSize) || size > uint64(len(data)) {
				return
			}
			if !yield(avifBox{kind: string(data[4:8]), payload: data[headerSize:size]}) {
				return
			}
			data = data[size:]
		}
	}
}

func avifDisplayConfig(config image.Config, metadata []byte) image.Config {
	if len(metadata) < 4 {
		return config
	}
	var primary uint32
	var properties []avifBox
	var associations [][]byte
	for box := range avifBoxes(metadata[4:]) {
		if box.kind == "pitm" && len(box.payload) >= 6 {
			if box.payload[0] == 0 {
				primary = uint32(binary.BigEndian.Uint16(box.payload[4:6]))
			} else if len(box.payload) >= 8 {
				primary = binary.BigEndian.Uint32(box.payload[4:8])
			}
		}
		if box.kind == "iprp" {
			for propertyBox := range avifBoxes(box.payload) {
				switch propertyBox.kind {
				case "ipco":
					for property := range avifBoxes(propertyBox.payload) {
						properties = append(properties, property)
					}
				case "ipma":
					associations = append(associations, propertyBox.payload)
				}
			}
		}
	}
	if primary == 0 {
		return config
	}
	cropped, rotated := false, false
	swapAxes := false
	for _, association := range associations {
		for _, index := range avifPrimaryProperties(association, primary) {
			if index == 0 || index > len(properties) {
				continue
			}
			property := properties[index-1]
			switch {
			case property.kind == "clap" && !cropped && len(property.payload) >= 32:
				cropped = true
				config = avifCleanAperture(config, property.payload)
			case property.kind == "irot" && !rotated && len(property.payload) > 0:
				rotated = true
				swapAxes = property.payload[0]&1 == 1
			}
		}
	}
	if swapAxes {
		config.Width, config.Height = config.Height, config.Width
	}
	return config
}

func avifCleanAperture(config image.Config, data []byte) image.Config {
	integer := func(offset int) int64 {
		return int64(int32(binary.BigEndian.Uint32(data[offset:])))
	}
	width, widthDenominator := integer(0), integer(4)
	height, heightDenominator := integer(8), integer(12)
	if widthDenominator <= 0 || heightDenominator <= 0 || width%widthDenominator != 0 || height%heightDenominator != 0 {
		return config
	}
	width /= widthDenominator
	height /= heightDenominator
	if width > 0 && width <= int64(config.Width) && height > 0 && height <= int64(config.Height) {
		config.Width, config.Height = int(width), int(height)
	}
	return config
}

func avifPrimaryProperties(data []byte, primary uint32) []int {
	if len(data) < 8 {
		return nil
	}
	wideID := data[0] != 0
	wideIndex := data[3]&1 != 0
	count := binary.BigEndian.Uint32(data[4:8])
	data = data[8:]
	for range count {
		idSize, indexSize := 2, 1
		if wideID {
			idSize = 4
		}
		if wideIndex {
			indexSize = 2
		}
		if len(data) <= idSize {
			break
		}
		id := uint32(binary.BigEndian.Uint16(data))
		if wideID {
			id = binary.BigEndian.Uint32(data)
		}
		size := int(data[idSize]) * indexSize
		data = data[idSize+1:]
		if len(data) < size {
			break
		}
		if id == primary {
			indices := make([]int, 0, size/indexSize)
			for offset := 0; offset < size; offset += indexSize {
				index := int(data[offset] & 0x7f)
				if wideIndex {
					index = int(binary.BigEndian.Uint16(data[offset:]) & 0x7fff)
				}
				indices = append(indices, index)
			}
			return indices
		}
		data = data[size:]
	}
	return nil
}
