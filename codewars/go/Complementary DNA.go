package kata

func DNAStrand(dna string) string {
	res := ""
	for _, char := range dna {
		switch string(char) {
		case "A":
			res = res + "T"
		case "T":
			res = res + "A"
		case "C":
			res = res + "G"
		case "G":
			res = res + "C"
		default:
			continue
		}
	}
	return res
}
