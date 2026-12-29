package validator

type IRandomnessValidator interface {
	Validate([]byte) (float64, bool)
}
