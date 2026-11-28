package mysort

// An interface in Go is a _custom_type_ that defines a set of method signatures (behavior) without providing the underlying implementation.
// Any type that implements all the methods listed in the interface automatically satisfies that interface.

//Empty Interface (any). Written as any (an alias for interface{}), it defines zero methods, meaning every Go type satisfies it.

// --------------------------------------------------
// Declaration of the Interface
// --------------------------------------------------
type Interface interface {
	Len() int
	Less(i, j int) bool
	Swap(i, j int)
}

// --------------------------------------------------
// func Sort(data Interface)
// --------------------------------------------------
func Sort(data Interface) {
	//Shell sort
	// Step by Step
	// Start with a large gap (usually half the array size).
	// Compare elements that are gap apart.
	// If they’re in the wrong order, swap them.
	// Reduce the gap (usually gap = gap / 2).
	// Repeat until gap = 1 (normal insertion sort)
	var n int = data.Len()

	if n <= 1 {
		return
	}

	for gap := n / 2; gap > 0; gap = gap / 2 {
		for i := gap; i < n; i++ {
			for j := i; j >= gap; j -= gap {
				if !data.Less(j-gap, j) {
					data.Swap(j-gap, j)
				} else {
					break // If elements are equal hits else and executes break without doing an unnecessary swap.
				}
			}
		}
	}

	return
}

// --------------------------------------------------
// type IntSlice and its functions/methods
// --------------------------------------------------
type IntSlice []int

func (x IntSlice) Len() int           { return len(x) }
func (x IntSlice) Less(i, j int) bool { return x[i] < x[j] }
func (x IntSlice) Swap(i, j int)      { x[i], x[j] = x[j], x[i] }

// --------------------------------------------------
// type Float64Slice and its functions/methods
// --------------------------------------------------
type Float64Slice []float64

func (x Float64Slice) Len() int           { return len(x) }
func (x Float64Slice) Less(i, j int) bool { return x[i] < x[j] || (x[i] != x[i] && x[j] == x[j]) }

// Detect NaN without importing math by checking f != f, because under the IEEE 754 floating-point standard,
// NaN is the only value in Go that is not equal to itself.
// x[i] != x[i] evaluates to true only when x[i] is NaN (this is actually how Go's standard library math.IsNaN is implemented under the hood).
// x[j] == x[j] evaluates to true only when x[j] is a normal number (not NaN).
// Together, (x[i] != x[i] && x[j] == x[j]) moves all NaN values cleanly to the front of the slice without needing any imports.
func (x Float64Slice) Swap(i, j int) { x[i], x[j] = x[j], x[i] }

// --------------------------------------------------
// func Ints(x []int)
// --------------------------------------------------
func Ints(x []int) {
	Sort(IntSlice(x))
}

// --------------------------------------------------
// func Float64s(x []float64)
// --------------------------------------------------
func Float64s(x []float64) {
	Sort(Float64Slice(x))
}

// --------------------------------------------------
// Custom type (strings ordered by length)
// --------------------------------------------------
type StringSlice []string

func (x StringSlice) Len() int           { return len(x) }
func (x StringSlice) Less(i, j int) bool { return len(x[i]) < len(x[j]) }
func (x StringSlice) Swap(i, j int)      { x[i], x[j] = x[j], x[i] }

func Strs(x []string) {
	Sort(StringSlice(x))
}
