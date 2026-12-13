// 1844. Replace All Digits with Characters (Easy)
// https://leetcode.com/problems/replace-all-digits-with-characters/
// Runtime: 0 ms (beats 100.0%) · Memory: 4.8 MB (beats 5.9%)

func replaceDigits(s string) string {
    res := ""

    for i := 0; i < len(s); i++ {
        if i%2 == 0 {
            res += string(s[i])
        } else {
            res += string(s[i-1] + (s[i] - '0'))
        }
    }

    return res
}
