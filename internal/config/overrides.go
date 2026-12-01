package config

// Overrides holds values set by CLI flags. A nil field means "not set", so
// the file or default value is kept. The CLI fills a field only when
// cmd.Flags().Changed(name) is true.
type Overrides struct {
	Workers     *int
	Format      *string
	MinSeverity *string
	NoColor     *bool
	CI          *bool
	FailOn      *string
}

// Apply layers flag values on top of c. Call Validate afterwards.
func (c *Config) Apply(o Overrides) {
	if o.Workers != nil {
		c.Analysis.Workers = *o.Workers
	}
	if o.Format != nil {
		c.Reporting.Format = *o.Format
	}
	if o.MinSeverity != nil {
		c.Reporting.MinSeverity = *o.MinSeverity
	}
	if o.NoColor != nil {
		c.Reporting.NoColor = *o.NoColor
	}
	if o.CI != nil {
		c.CI.Enabled = *o.CI
	}
	if o.FailOn != nil {
		c.CI.FailOn = *o.FailOn
		c.CI.Enabled = true // setting a threshold implies CI mode
	}
}
