class Solution:
    def firstUniqChar(self, s: str) -> int:
        record = {}
        for i in range(len(s)):
            if s[i] not in record:
                record[s[i]] = i
            else:
                record[s[i]] = -1
        lowest = -1
        for char, index in record.items():
            if index != -1:
                if lowest == -1:
                    lowest = index
                if index < lowest:
                    lowest = index
        return lowest