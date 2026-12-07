/** 
 * Forward declaration of guess API.
 * @param  num   your guess
 * @return 	     -1 if num is higher than the picked number
 *			      1 if num is lower than the picked number
 *               otherwise return 0
 * func guess(num int) int;
 */

func guessNumber(n int) int {
	low := 1
	high := math.MaxInt

	for {
		mid := low + (high - low) / 2

		res := guess(mid)

		if res == -1 {
			high = mid - 1
		} else if res == 1 {
			low = mid + 1
		} else {
			return mid
		}
	}
	return -1
}
