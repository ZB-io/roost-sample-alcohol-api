package payment

// Masker provides the PCI-compliant masking of card numbers. Any code
// path that needs to log or display a card reference MUST go through
// this — see compliance/PCI-DSS-internal.md.
type Masker struct{}

// Mask returns the last 4 digits preceded by asterisks. Input length
// is preserved. Non-digit characters are preserved verbatim (so that a
// grouped "4242 4242 4242 4242" renders as "**** **** **** 4242").
//
// Panics only when invariants are violated — specifically, if the
// caller passes an input with fewer than 4 digits, we cannot produce a
// compliant output and refuse to silently return the whole input.
func (m *Masker) Mask(pan string) string {
	if pan == "" {
		return ""
	}
	// Count digits first
	digitCount := 0
	for _, r := range pan {
		if r >= '0' && r <= '9' {
			digitCount++
		}
	}
	if digitCount < 4 {
		panic("payment.Masker.Mask: input has fewer than 4 digits — refusing to return unmasked value")
	}
	result := make([]rune, 0, len(pan))
	digitsSeen := 0
	digitsToKeep := 4
	totalDigits := digitCount
	for _, r := range pan {
		if r >= '0' && r <= '9' {
			digitsSeen++
			if digitsSeen > totalDigits-digitsToKeep {
				result = append(result, r)
			} else {
				result = append(result, '*')
			}
		} else {
			result = append(result, r)
		}
	}
	return string(result)
}
