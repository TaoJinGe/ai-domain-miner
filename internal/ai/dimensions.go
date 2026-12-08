package ai

// Dimension parsing is deliberately tolerant: different OpenAI-compatible
// models return the six dimensions nested, flattened, renamed or as an array.

func parseDimensions(m map[string]any) DimensionScores {
	d := readDimensionMap(m)
	if d.empty() {
		// Models sometimes put the six scores under "dimensions" or at top level.
		for _, key := range []string{"dimension_scores", "dimensions", "dimensionScores"} {
			nested, ok := m[key].(map[string]any)
			if !ok {
				continue
			}
			if candidate := readDimensionMap(nested); !candidate.empty() {
				return candidate
			}
		}
	}
	if d.empty() {
		for _, key := range []string{"dimension_scores", "dimensions"} {
			arr, ok := m[key].([]any)
			if !ok || len(arr) < 6 {
				continue
			}
			values := make([]float64, 0, 6)
			for _, raw := range arr[:6] {
				if n, ok := raw.(float64); ok {
					values = append(values, clamp(n, 0, 10))
				}
			}
			if len(values) == 6 {
				return DimensionScores{BusinessFit: values[0], UserClarity: values[1],
					Memorability: values[2], Language: values[3], Brevity: values[4], BrandPotential: values[5]}
			}
		}
	}
	return d
}

func readDimensionMap(m map[string]any) DimensionScores {
	return DimensionScores{
		BusinessFit:    clamp(numberFieldDefault(m, 0, "businessFit", "business_fit"), 0, 10),
		UserClarity:    clamp(numberFieldDefault(m, 0, "userClarity", "user_clarity"), 0, 10),
		Memorability:   clamp(numberFieldDefault(m, 0, "memorability"), 0, 10),
		Language:       clamp(numberFieldDefault(m, 0, "language"), 0, 10),
		Brevity:        clamp(numberFieldDefault(m, 0, "brevity"), 0, 10),
		BrandPotential: clamp(numberFieldDefault(m, 0, "brandPotential", "brand_potential"), 0, 10),
	}
}

func (d DimensionScores) empty() bool {
	return d.BusinessFit == 0 && d.UserClarity == 0 && d.Memorability == 0 &&
		d.Language == 0 && d.Brevity == 0 && d.BrandPotential == 0
}
