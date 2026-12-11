//golangcitest:args -Emodernize
//golangcitest:config_path testdata/modernize_enable.yml
package testdata

func _(x interface{}) {} // want "interface{} can be replaced by any"

func smaller(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func copyMap(dst, src map[int]int) {
	for k, v := range src {
		dst[k] = v
	}
}
