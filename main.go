package main

import (
	"context"
	"fmt"
	"gameauth_v2/adapter/redis"
	"gameauth_v2/config"
	"gameauth_v2/delivery/httpserver"

	// "gameauth_v2/repository/migrator"
	"gameauth_v2/repository/mysql"
	"gameauth_v2/repository/mysql/mysqlaccesscontrol"
	"gameauth_v2/repository/mysql/mysqluser"
	"gameauth_v2/repository/redis/redismatching"
	"gameauth_v2/repository/redis/redispresence"
	"gameauth_v2/scheduler"
	"gameauth_v2/service/authorizationservice"
	"gameauth_v2/service/authservice"
	"gameauth_v2/service/backofficeuserservice"
	"gameauth_v2/service/matchingservice"
	"gameauth_v2/service/presenceservice"
	"gameauth_v2/service/userservice"
	"gameauth_v2/validator/matchingvalidator"
	"gameauth_v2/validator/uservalidator"
	presenceClient "gameauth_v2/adapter/presence"
	"os"
	"os/signal"
	"sync"
	"time"

	"google.golang.org/grpc"
)

const (
	JwtSignKey = ""
)

func main() {
	// TODO - read config path from command line
	cfg := config.Load("config.yml")
	fmt.Printf("cfg: %+v\n", cfg)

	// TODO - add command for migrations
	// mgr := migrator.New(cfg.Mysql)
	// mgr.Up()

	presenceGrpcConn, err := grpc.Dial(":8086", grpc.WithInsecure())
	if err != nil {
		panic(err)
	}
	defer presenceGrpcConn.Close()

	// TODO - add struct and add these returned items as struct field
	authSvc, userSvc, userValidator, backofficeSvc, authorizationSvc, matchingSvc, matchingV, presenceSvc := setupServices(cfg, presenceGrpcConn)

	server := httpserver.New(
		cfg, authSvc, userSvc, userValidator, backofficeSvc, authorizationSvc, matchingSvc, matchingV, presenceSvc)
	go func() {
		server.Serve()
	}()

	done := make(chan bool)
	var wg sync.WaitGroup
	go func() {
		sch := scheduler.New(cfg.Scheduler, matchingSvc)

		wg.Add(1)
		sch.Start(done, &wg)
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit

	ctx := context.Background()
	ctxWithTimeout, cancel := context.WithTimeout(ctx, cfg.Application.GracefulShutdownTimeout)
	defer cancel()

	if err := server.Router.Shutdown(ctxWithTimeout); err != nil {
		fmt.Println("http server shutdown error", err)
	}

	fmt.Println("received interrupt signal, shutting down gracefully..")
	done <- true
	time.Sleep(cfg.Application.GracefulShutdownTimeout)

	// TODO - the context doesn't wait for scheduler to finish its job..
	<-ctxWithTimeout.Done()

	wg.Wait()
}

func setupServices(cfg config.Config, presenceGrpcConn *grpc.ClientConn) (
	authservice.Service, userservice.Service, uservalidator.Validator,
	backofficeuserservice.Service, authorizationservice.Service,
	matchingservice.Service, matchingvalidator.Validator,
	presenceservice.Service,
) {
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

	presenceRepo := redispresence.New(redisAdapter)
	presenceSvc := presenceservice.New(cfg.PresenceService, presenceRepo)

	matchingRepo := redismatching.New(redisAdapter)

	presenceAdapter := presenceClient.New(presenceGrpcConn)

	matchingSvc := matchingservice.New(cfg.MatchingService, matchingRepo, presenceAdapter)

	return authSvc, userSvc, uV, backofficeUserSvc, authorizationSvc, matchingSvc, matchingV, presenceSvc
}