package imageproc

import (
	"image"
	"image/color"
	"math"
)

// ColorReference defines the white balance reference area on the μPAD
type ColorReference struct {
	// Expected white reference values (calibrated under standard illumination D65)
	RefR uint8
	RefG uint8
	RefB uint8
	// Tolerance for reference detection (0-255)
	Tolerance uint8
}

// DefaultWhiteReference returns the standard D65 illuminant white point
func DefaultWhiteReference() ColorReference {
	return ColorReference{
		RefR:      245, // Slightly off pure white to account for paper base
		RefG:      245,
		RefB:      250, // Paper typically has slight blue tint
		Tolerance: 30,
	}
}

// ReferenceBasedColorCorrector performs real-time color calibration
// using the white reference area on the μPAD device
type ReferenceBasedColorCorrector struct {
	reference ColorReference
}

// NewReferenceBasedColorCorrector creates a new color corrector with given reference
func NewReferenceBasedColorCorrector(ref ColorReference) *ReferenceBasedColorCorrector {
	return &ReferenceBasedColorCorrector{
		reference: ref,
	}
}

// Correct applies white balance correction to the entire image
// Algorithm:
// 1. Detect white reference region (user-specified coordinates or auto-detect)
// 2. Calculate actual RGB values in reference region
// 3. Compute channel-wise gain factors: gain_R = RefR / ActualR, etc.
// 4. Apply gain factors to all pixels
// 5. Clamp values to valid range [0, 255]
func (c *ReferenceBasedColorCorrector) Correct(src image.Image, refRegion image.Rectangle) image.Image {
	bounds := src.Bounds()

	// Step 1 & 2: Calculate average RGB in reference region
	avgR, avgG, avgB := c.calculateAverageRGB(src, refRegion)

	// Avoid division by zero
	if avgR < 10 {
		avgR = 10
	}
	if avgG < 10 {
		avgG = 10
	}
	if avgB < 10 {
		avgB = 10
	}

	// Step 3: Compute gain factors (Von Kries adaptation)
	gainR := float64(c.reference.RefR) / float64(avgR)
	gainG := float64(c.reference.RefG) / float64(avgG)
	gainB := float64(c.reference.RefB) / float64(avgB)

	// Apply gamma correction for perceptual uniformity
	gamma := 1.0 / 2.2
	gainR = math.Pow(gainR, gamma)
	gainG = math.Pow(gainG, gamma)
	gainB = math.Pow(gainB, gamma)

	// Step 4 & 5: Apply correction to all pixels
	dst := image.NewRGBA(bounds)

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, b, a := src.At(x, y).RGBA()

			// Apply gain factors
			newR := float64(r>>8) * gainR
			newG := float64(g>>8) * gainG
			newB := float64(b>>8) * gainB

			// Clamp to valid range
			if newR > 255 {
				newR = 255
			}
			if newG > 255 {
				newG = 255
			}
			if newB > 255 {
				newB = 255
			}

			dst.Set(x, y, color.RGBA{
				R: uint8(newR),
				G: uint8(newG),
				B: uint8(newB),
				A: uint8(a >> 8),
			})
		}
	}

	return dst
}

// CorrectWithGains applies pre-calculated gain factors (for batch processing)
func (c *ReferenceBasedColorCorrector) CorrectWithGains(src image.Image, gainR, gainG, gainB float64) image.Image {
	bounds := src.Bounds()
	dst := image.NewRGBA(bounds)

	gamma := 1.0 / 2.2
	gainR = math.Pow(gainR, gamma)
	gainG = math.Pow(gainG, gamma)
	gainB = math.Pow(gainB, gamma)

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, b, a := src.At(x, y).RGBA()

			newR := float64(r>>8) * gainR
			newG := float64(g>>8) * gainG
			newB := float64(b>>8) * gainB

			if newR > 255 {
				newR = 255
			}
			if newG > 255 {
				newG = 255
			}
			if newB > 255 {
				newB = 255
			}

			dst.Set(x, y, color.RGBA{
				R: uint8(newR),
				G: uint8(newG),
				B: uint8(newB),
				A: uint8(a >> 8),
			})
		}
	}

	return dst
}

// CalculateGains computes gain factors from a reference region without applying them
func (c *ReferenceBasedColorCorrector) CalculateGains(src image.Image, refRegion image.Rectangle) (gainR, gainG, gainB float64) {
	avgR, avgG, avgB := c.calculateAverageRGB(src, refRegion)

	if avgR < 10 {
		avgR = 10
	}
	if avgG < 10 {
		avgG = 10
	}
	if avgB < 10 {
		avgB = 10
	}

	gainR = float64(c.reference.RefR) / float64(avgR)
	gainG = float64(c.reference.RefG) / float64(avgG)
	gainB = float64(c.reference.RefB) / float64(avgB)

	return
}

// calculateAverageRGB computes the mean RGB values within a region
func (c *ReferenceBasedColorCorrector) calculateAverageRGB(src image.Image, region image.Rectangle) (avgR, avgG, avgB float64) {
	var sumR, sumG, sumB float64
	count := 0

	for y := region.Min.Y; y < region.Max.Y; y++ {
		for x := region.Min.X; x < region.Max.X; x++ {
			r, g, b, _ := src.At(x, y).RGBA()
			sumR += float64(r >> 8)
			sumG += float64(g >> 8)
			sumB += float64(b >> 8)
			count++
		}
	}

	if count == 0 {
		return 255, 255, 255
	}

	return sumR / float64(count), sumG / float64(count), sumB / float64(count)
}

// GrayWorldColorCorrection implements the Gray World assumption algorithm
// Assumes the average color in a scene should be gray
func GrayWorldColorCorrection(src image.Image) image.Image {
	bounds := src.Bounds()

	// Calculate average RGB
	var sumR, sumG, sumB float64
	count := 0

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, b, _ := src.At(x, y).RGBA()
			sumR += float64(r >> 8)
			sumG += float64(g >> 8)
			sumB += float64(b >> 8)
			count++
		}
	}

	if count == 0 {
		return src
	}

	avgR := sumR / float64(count)
	avgG := sumG / float64(count)
	avgB := sumB / float64(count)

	// Calculate gray value (average of averages)
	gray := (avgR + avgG + avgB) / 3.0

	if avgR < 1 {
		avgR = 1
	}
	if avgG < 1 {
		avgG = 1
	}
	if avgB < 1 {
		avgB = 1
	}

	// Compute gains
	gainR := gray / avgR
	gainG := gray / avgG
	gainB := gray / avgB

	// Apply correction
	dst := image.NewRGBA(bounds)

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, b, a := src.At(x, y).RGBA()

			newR := float64(r>>8) * gainR
			newG := float64(g>>8) * gainG
			newB := float64(b>>8) * gainB

			if newR > 255 {
				newR = 255
			}
			if newG > 255 {
				newG = 255
			}
			if newB > 255 {
				newB = 255
			}

			dst.Set(x, y, color.RGBA{
				R: uint8(newR),
				G: uint8(newG),
				B: uint8(newB),
				A: uint8(a >> 8),
			})
		}
	}

	return dst
}
