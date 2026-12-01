package database

// Exported for the tests of package database_test, which
// use dbtest and so cannot be in this package.
var (
	// OpenFS is open: Open with other migrations.
	OpenFS = open
	// Embedded holds the migrations that Open applies, under migrations/.
	Embedded = migrations
)
