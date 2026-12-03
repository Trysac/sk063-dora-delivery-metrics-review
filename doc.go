// Package doradeliverymetricsreview is a small, dependency-free Go library: Compute DORA metrics (lead time, deploy frequency, change failure rate, recovery time) from provided CSV files, interpret the bands and propose actions. Offline; the user exports the data
//
// The public API is every exported identifier of this root package. Functions are pure: they do
// no I/O, keep no global mutable state and report invalid input through returned errors.
package doradeliverymetricsreview
