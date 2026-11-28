package engine

// conditionMet checks a value against any supplied bounds.
func conditionMet(value float64, equals, above, below *float64) bool {
	if equals != nil && value != *equals {
		return false
	}
	if above != nil && value <= *above {
		return false
	}
	if below != nil && value >= *below {
		return false
	}
	return true
}
