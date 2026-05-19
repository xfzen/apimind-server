package svc

import (
	"apimind/config"
	persist "apimind/internal/infra/persistence/mongo"
	groupsvc "apimind/internal/service/group"
	ifacesvc "apimind/internal/service/interface"
	projectsvc "apimind/internal/service/project"
	usersvc "apimind/internal/service/user"
	"apimind/pkg/mongocompat"
	yapisession "apimind/pkg/yapi/session"
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
)

type ServiceContext struct {
	Config           config.Config
	MongoClient      *mongo.Client
	MongoDB          *mongo.Database
	Sequences        *mongocompat.SequenceStore
	Users            *persist.UserRepository
	Groups           *persist.GroupRepository
	Projects         *persist.ProjectRepository
	Interfaces       *persist.InterfaceRepository
	Categories       *persist.InterfaceCategoryRepository
	Logs             *persist.LogRepository
	Sessions         *yapisession.Codec
	UserService      *usersvc.Service
	GroupService     *groupsvc.Service
	ProjectService   *projectsvc.Service
	InterfaceService *ifacesvc.Service
}

func NewServiceContext(c config.Config) *ServiceContext {
	ctx := context.Background()
	client, err := mongocompat.Connect(ctx, c.Mongo.URI)
	if err != nil {
		panic(fmt.Sprintf("connect MongoDB %s: %v", c.Mongo.URI, err))
	}
	db := client.Database(c.Mongo.Database)
	sequences, err := mongocompat.NewSequenceStore(ctx, db, c.Yapi.SequenceStep)
	if err != nil {
		_ = client.Disconnect(context.Background())
		panic(fmt.Sprintf("initialize MongoDB identity counters: %v", err))
	}
	userRepo, err := persist.NewUserRepository(db, sequences)
	if err != nil {
		_ = client.Disconnect(context.Background())
		panic(fmt.Sprintf("initialize user repository: %v", err))
	}
	groupRepo, err := persist.NewGroupRepository(db, sequences)
	if err != nil {
		_ = client.Disconnect(context.Background())
		panic(fmt.Sprintf("initialize group repository: %v", err))
	}
	projectRepo, err := persist.NewProjectRepository(db, sequences)
	if err != nil {
		_ = client.Disconnect(context.Background())
		panic(fmt.Sprintf("initialize project repository: %v", err))
	}
	logRepo, err := persist.NewLogRepository(db, sequences)
	if err != nil {
		_ = client.Disconnect(context.Background())
		panic(fmt.Sprintf("initialize log repository: %v", err))
	}
	interfaceRepo, err := persist.NewInterfaceRepository(db, sequences)
	if err != nil {
		_ = client.Disconnect(context.Background())
		panic(fmt.Sprintf("initialize interface repository: %v", err))
	}
	categoryRepo, err := persist.NewInterfaceCategoryRepository(db, sequences)
	if err != nil {
		_ = client.Disconnect(context.Background())
		panic(fmt.Sprintf("initialize interface category repository: %v", err))
	}
	sessionCodec := yapisession.NewCodec(30 * 24 * time.Hour)
	userService := &usersvc.Service{
		Users:           userRepo,
		Sessions:        sessionCodec,
		RegisterEnabled: c.Yapi.RegisterEnabled,
		LDAPEnabled:     c.Yapi.LDAPEnabled,
		TokenTTL:        30 * 24 * time.Hour,
	}
	groupService := &groupsvc.Service{Groups: groupRepo}
	projectService := &projectsvc.Service{Projects: projectRepo, Categories: categoryRepo, Interfaces: interfaceRepo}
	interfaceService := &ifacesvc.Service{Interfaces: interfaceRepo, Categories: categoryRepo}
	return &ServiceContext{
		Config:           c,
		MongoClient:      client,
		MongoDB:          db,
		Sequences:        sequences,
		Users:            userRepo,
		Groups:           groupRepo,
		Projects:         projectRepo,
		Interfaces:       interfaceRepo,
		Categories:       categoryRepo,
		Logs:             logRepo,
		Sessions:         sessionCodec,
		UserService:      userService,
		GroupService:     groupService,
		ProjectService:   projectService,
		InterfaceService: interfaceService,
	}
}
