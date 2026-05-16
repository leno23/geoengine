package config

type QueryLimits struct {
	MaxResults     int
	MaxRadius      float64
	MaxBatchSize   int
	MaxMetadataLen int
}

func DefaultQueryLimits() QueryLimits {
	return QueryLimits{
		MaxResults:     10000,
		MaxRadius:      1000.0,
		MaxBatchSize:   1000,
		MaxMetadataLen: 10240,
	}
}

func (ql *QueryLimits) Validate() error {
	if ql.MaxResults < 1 || ql.MaxResults > 100000 {
		return ErrInvalidLimit
	}
	if ql.MaxRadius <= 0 {
		return ErrInvalidRadius
	}
	return nil
}
