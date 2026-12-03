// Package finopssavingsplan is a small, dependency-free Go library: Turn a cloud billing CSV export and a resource inventory file into a prioritized savings plan: rightsizing, reservations, scheduled shutdown, idle resources, with monthly savings estimates. Offline
//
// The public API is every exported identifier of this root package. Functions are pure: they do
// no I/O, keep no global mutable state and report invalid input through returned errors.
package finopssavingsplan
