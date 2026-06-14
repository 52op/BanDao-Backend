package services

import (
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"os"
)

func compressImage(inputPath, outputPath string) error {
	f, err := os.Open(inputPath)
	if err != nil {
		return err
	}
	defer f.Close()

	img, format, err := image.Decode(f)
	if err != nil {
		return err
	}

	out, err := os.Create(outputPath)
	if err != nil {
		return err
	}
	defer out.Close()

	switch format {
	case "jpeg":
		return jpeg.Encode(out, img, &jpeg.Options{Quality: 80})
	case "png":
		encoder := &png.Encoder{CompressionLevel: png.BestCompression}
		return encoder.Encode(out, img)
	default:
		f.Seek(0, 0)
		_, err := io.Copy(out, f)
		return err
	}
}
