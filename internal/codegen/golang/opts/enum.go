package opts

import "fmt"

const (
	SQLPackagePGXV5 string = "pgx/v5"
)

var validPackages = map[string]struct{}{
	string(SQLPackagePGXV5): {},
}

func validatePackage(sqlPackage string) error {
	if _, found := validPackages[sqlPackage]; !found {
		return fmt.Errorf("unknown SQL package: %s", sqlPackage)
	}
	return nil
}
