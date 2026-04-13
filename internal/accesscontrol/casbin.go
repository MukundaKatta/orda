package accesscontrol

import (
	"fmt"

	"github.com/casbin/casbin/v3"
	gormadapter "github.com/casbin/gorm-adapter/v3"
	_ "github.com/go-sql-driver/mysql"
	"github.com/scharph/orda/internal/config"
)

const (
	driver_name = "mysql"
)

func enforcer() (*casbin.Enforcer, error) {
	c := config.GetConfig().Database
	s := config.GetConfig().Server

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/",
		c.User, c.Password, c.Host, c.Port,
	)

	a, err := gormadapter.NewAdapter(driver_name, dsn) // Your driver and data source.
	if err != nil {
		return nil, err
	}

	e, err := casbin.NewEnforcer(s.EnforcerFile, a)
	if err != nil {
		return nil, err
	}

	e.LoadPolicy()

	return e, nil
}
