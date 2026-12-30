package kata

func FindMissingLetter(chars []rune) rune {
	lastUnicode := chars[0]
	for i := 1; i < len(chars)-1; i++ {
		if lastUnicode+1 != chars[i] {
			return lastUnicode + 1
		}
		lastUnicode = chars[i]
	}
	return lastUnicode + 1
}
