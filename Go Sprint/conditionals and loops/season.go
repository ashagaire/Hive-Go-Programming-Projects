package sprint

func Season(month string) string {
	message := ""
	switch month {
	case "jan", "feb", "dec":
		message = "winter"
	case "mar", "apr", "may":
		message = "spring"
	case "jun", "jul", "aug":
		message = "summer"
	case "sep", "oct", "nov":
		message = "autumn"
	default:
		message = "invalid input: "+month
	}
	return message
}
