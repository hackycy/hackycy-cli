package fsthumbnail

import (
	"encoding/xml"
	"errors"
	"image"
	"io"
	"math"
	"strconv"
	"strings"
)

func svgImageConfig(header io.Reader) (image.Config, error) {
	reader := xml.NewDecoder(header)
	for {
		token, err := reader.Token()
		if err != nil {
			return image.Config{}, err
		}
		element, ok := token.(xml.StartElement)
		if !ok {
			continue
		}
		if element.Name.Local != "svg" || (element.Name.Space != "" && element.Name.Space != "http://www.w3.org/2000/svg") {
			return image.Config{}, errors.New("missing SVG root element")
		}
		var width, height, viewWidth, viewHeight float64
		for _, attribute := range element.Attr {
			switch attribute.Name.Local {
			case "width":
				width = svgLength(attribute.Value)
			case "height":
				height = svgLength(attribute.Value)
			case "viewBox":
				fields := strings.Fields(strings.ReplaceAll(attribute.Value, ",", " "))
				if len(fields) == 4 {
					viewWidth, _ = strconv.ParseFloat(fields[2], 64)
					viewHeight, _ = strconv.ParseFloat(fields[3], 64)
				}
			}
		}
		if viewWidth > 0 && viewHeight > 0 {
			switch {
			case width > 0 && height == 0:
				height = width * viewHeight / viewWidth
			case height > 0 && width == 0:
				width = height * viewWidth / viewHeight
			case width == 0 && height == 0:
				width, height = viewWidth, viewHeight
			}
		}
		if width == 0 {
			width = 300
		}
		if height == 0 {
			height = 150
		}
		// Bound vector dimensions so extreme viewport values cannot destabilize layout.
		if !(width > 0 && width <= 1<<20 && height > 0 && height <= 1<<20) {
			return image.Config{}, errors.New("invalid SVG dimensions")
		}
		return image.Config{Width: max(1, int(math.Round(width))), Height: max(1, int(math.Round(height)))}, nil
	}
}

func svgLength(value string) float64 {
	value = strings.TrimSpace(value)
	factor := 1.0
	if len(value) > 2 {
		switch value[len(value)-2:] {
		case "px":
		case "in":
			factor = 96
		case "cm":
			factor = 96 / 2.54
		case "mm":
			factor = 96 / 25.4
		case "pt":
			factor = 96 / 72.0
		case "pc":
			factor = 16
		default:
			length, _ := strconv.ParseFloat(value, 64)
			return max(0, length)
		}
		value = value[:len(value)-2]
	}
	length, _ := strconv.ParseFloat(value, 64)
	return max(0, length*factor)
}
