package ip

func IsAllowed(
	ip string,
	allowed []string,
) bool {

	if len(allowed) == 0 {
		return true
	}

	for _, allowedIP := range allowed {
		if ip == allowedIP {
			return true
		}
	}

	return false
}
