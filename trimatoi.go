package piscine

func TrimAtoi(s string) int {
	if len(s) == 0 {
		return 0
	}

	result := 0
	sign := 1
	encounteredSign := false

	for i := 0; i < len(s); i++ {
		if s[i] == '-' && !encounteredSign {
			if result < 1 {
				sign = -1
				encounteredSign = true
				continue
			}
		}
		if s[i] >= '0' && s[i] <= '9' {
			result = result*10 + int(s[i]-'0')
		} else if s[i] == '-' && encounteredSign {
			break
		} else {
			continue
		}
	}
	return sign * result
}
