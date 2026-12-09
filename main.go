package main

import (
	"fmt"
	"gameauth_v2/adapter/redis"
	"gameauth_v2/config"
	"gameauth_v2/delivery/httpserver"
	"gameauth_v2/repository/migrator"
	"gameauth_v2/repository/mysql"
	"gameauth_v2/repository/mysql/mysqlaccesscontrol"
	"gameauth_v2/repository/mysql/mysqluser"
	"gameauth_v2/repository/redis/redismatching"
	"gameauth_v2/service/authorizationservice"
	"gameauth_v2/service/authservice"
	"gameauth_v2/service/backofficeuserservice"
	"gameauth_v2/service/matchingservice"
	"gameauth_v2/service/userservice"
	"gameauth_v2/validator/matchingvalidator"
	"gameauth_v2/validator/uservalidator"
)

const (
	JwtSignKey = ""
)

func main() {
	// TODO - read config path from command line

	cfg := config.Load("config.yml")
	fmt.Printf("cfg: %+v\n", cfg)

	// TODO - add command for migrations
	mgr := migrator.New(cfg.Mysql)
	mgr.Up()

	// TODO - add struct and add these returned items as struct field
	authSvc, userSvc, userValidator, backofficeSvc, authorizationSvc, matchingSvc, matchingV := setupServices(cfg)

	server := httpserver.New(cfg, authSvc, userSvc, userValidator, backofficeSvc, authorizationSvc, matchingSvc, matchingV)

	fmt.Println("start echo server")
	server.Serve()
}

func setupServices(cfg config.Config) (
	authservice.Service, userservice.Service, uservalidator.Validator,
	backofficeuserservice.Service, authorizationservice.Service,
	matchingservice.Service, matchingvalidator.Validator,) {
	authSvc := authservice.New(cfg.Auth)

	MysqlRepo := mysql.New(cfg.Mysql)

	userMysql := mysqluser.New(MysqlRepo)
	userSvc := userservice.New(authSvc, userMysql)

	backofficeUserSvc := backofficeuserservice.New()

	aclMysql := mysqlaccesscontrol.New(MysqlRepo)
	authorizationSvc := authorizationservice.New(aclMysql)

	uV := uservalidator.New(userMysql)

	matchingV := matchingvalidator.New()

	redisAdapter := redis.New(cfg.Redis)
	matchingRepo := redismatching.New(redisAdapter)
	matchingSvc := matchingservice.New(cfg.MatchingService, matchingRepo)

	return authSvc, userSvc, uV, backofficeUserSvc, authorizationSvc, matchingSvc, matchingV
}
