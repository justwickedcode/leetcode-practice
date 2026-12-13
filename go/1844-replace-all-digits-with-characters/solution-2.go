// 1844. Replace All Digits with Characters (Easy)
// https://leetcode.com/problems/replace-all-digits-with-characters/
// Runtime: 0 ms (beats 100.0%) · Memory: 4.6 MB (beats 64.7%)

func replaceDigits(s string) string {
    var b strings.Builder
    length := len(s)
    b.Grow(length) // Pre-allocates exact memory once (0 reallocations)

    for i := 0; i < length; i++ {
        if i%2 == 0 {
            b.WriteByte(s[i])
        } else {
            b.WriteByte(s[i-1] + s[i] - '0')
        }
    }

    return b.String() // Zero-copy conversion under the hood
}
