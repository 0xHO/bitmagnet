package bloom

//
// This is a very basic benchmark for false positive/negative rates of the stable bloom filter;
// leaving it in placs as it's handy to have.
//
// stable_test.go:23: 25000091
// stable_test.go:39: fn 17355
// stable_test.go:47: fp 8865
//
// This output demonstrates:
// - The stable bloom filter can be encoded to 25MB
// - The false negative rate averages 1.7437% for the last million deleted torrents
// - At a stable state the false positive rate is 0.09023%
