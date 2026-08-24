package svc

import (
	"apimind/config"
	"apimind/internal/contract"
	ecpintegration "apimind/internal/ecp"
	legacyauth "apimind/internal/ecp/legacyauth"
	persist "apimind/internal/infra/persistence/mongo"
	mockruntime "apimind/internal/mock"
	advmocksvc "apimind/internal/service/advmock"
	colsvc "apimind/internal/service/col"
	docsvc "apimind/internal/service/doc"
	groupsvc "apimind/internal/service/group"
	ifacesvc "apimind/internal/service/interface"
	projectsvc "apimind/internal/service/project"
	templatesvc "apimind/internal/service/template"
	usersvc "apimind/internal/service/user"
	wikisvc "apimind/internal/service/wiki"
	"apimind/pkg/mongocompat"
	yapisession "apimind/pkg/yapi/session"
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
)

type ServiceContext struct {
	Config             config.Config
	MongoClient        *mongo.Client
	MongoDB            *mongo.Database
	Sequences          *mongocompat.SequenceStore
	Users              *persist.UserRepository
	Avatars            *persist.AvatarRepository
	Groups             *persist.GroupRepository
	Projects           *persist.ProjectRepository
	Interfaces         *persist.InterfaceRepository
	Categories         *persist.InterfaceCategoryRepository
	Collections        *persist.InterfaceCollectionRepository
	Cases              *persist.InterfaceCaseRepository
	Wikis              *persist.WikiRepository
	Docs               *persist.DocRepository
	AdvancedMocks      *persist.AdvancedMockRepository
	AdvancedMockCases  *persist.AdvancedMockCaseRepository
	Tokens             *persist.TokenRepository
	ContractTokens     *persist.ContractTokenRepository
	Follows            *persist.FollowRepository
	Logs               *persist.LogRepository
	MockServer         *mockruntime.Dependencies
	Sessions           *yapisession.Codec
	UserService        *usersvc.Service
	GroupService       *groupsvc.Service
	ProjectService     *projectsvc.Service
	InterfaceService   *ifacesvc.Service
	ColService         *colsvc.Service
	AdvMockService     *advmocksvc.Service
	WikiService        *wikisvc.Service
	DocService         *docsvc.Service
	ContractService    *contract.Service
	TemplateService    *templatesvc.Service
	ECPClient          *ecpintegration.ConnectorClient
	ECPAuthorizer      ecpintegration.Authorizer
	ECPPrincipals      *ecpintegration.PrincipalResolver
	ECPResources       *ecpintegration.ResourceProvider
	ECPAuditOutbox     *persist.ECPAuditOutboxRepository
	ECPAuditDispatcher *ecpintegration.AuditDispatcher
	ECPProjection      *ecpintegration.ProjectionService
	ECPLifecycle       *ecpintegration.LifecycleCache
	ECPLogin           *ecpintegration.LoginFlow
	ECPKeySets         *ecpintegration.KeySetManager
	ECPCallbacks       *ecpintegration.CallbackSecurity
	LegacyAuthPolicy   *legacyauth.Policy
}

func readEnterpriseSecret(environmentName, fileName string) string {
	if fileName != "" {
		value, err := os.ReadFile(fileName)
		if err != nil || strings.TrimSpace(string(value)) == "" {
			panic(fmt.Sprintf("read enterprise secret %s: unavailable", fileName))
		}
		return strings.TrimSpace(string(value))
	}
	return os.Getenv(environmentName)
}

func NewServiceContext(c config.Config) *ServiceContext {
	if err := c.Enterprise.Validate(); err != nil {
		panic(err)
	}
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
	avatarRepo, err := persist.NewAvatarRepository(db, sequences)
	if err != nil {
		_ = client.Disconnect(context.Background())
		panic(fmt.Sprintf("initialize avatar repository: %v", err))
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
	collectionRepo, err := persist.NewInterfaceCollectionRepository(db, sequences)
	if err != nil {
		_ = client.Disconnect(context.Background())
		panic(fmt.Sprintf("initialize interface collection repository: %v", err))
	}
	caseRepo, err := persist.NewInterfaceCaseRepository(db, sequences)
	if err != nil {
		_ = client.Disconnect(context.Background())
		panic(fmt.Sprintf("initialize interface case repository: %v", err))
	}
	wikiRepo, err := persist.NewWikiRepository(db, sequences)
	if err != nil {
		_ = client.Disconnect(context.Background())
		panic(fmt.Sprintf("initialize wiki repository: %v", err))
	}
	docRepo, err := persist.NewDocRepository(db, sequences)
	if err != nil {
		_ = client.Disconnect(context.Background())
		panic(fmt.Sprintf("initialize doc repository: %v", err))
	}
	tokenRepo, err := persist.NewTokenRepository(db, sequences)
	if err != nil {
		_ = client.Disconnect(context.Background())
		panic(fmt.Sprintf("initialize token repository: %v", err))
	}
	contractTokenRepo, err := persist.NewContractTokenRepository(db, sequences)
	if err != nil {
		_ = client.Disconnect(context.Background())
		panic(fmt.Sprintf("initialize contract token repository: %v", err))
	}
	followRepo, err := persist.NewFollowRepository(db, sequences)
	if err != nil {
		_ = client.Disconnect(context.Background())
		panic(fmt.Sprintf("initialize follow repository: %v", err))
	}
	sessionCodec := yapisession.NewCodec(30 * 24 * time.Hour)
	userService := &usersvc.Service{
		Users:           userRepo,
		Sessions:        sessionCodec,
		RegisterEnabled: c.Yapi.RegisterEnabled,
		LDAPEnabled:     c.Yapi.LDAPEnabled,
		TokenTTL:        30 * 24 * time.Hour,
	}
	if c.Yapi.DefaultUserEnabled {
		if err := userService.EnsureDefaultUser(ctx, usersvc.RegisterInput{
			Email:    c.Yapi.DefaultUsername,
			Username: c.Yapi.DefaultUsername,
			Password: c.Yapi.DefaultPassword,
		}); err != nil {
			_ = client.Disconnect(context.Background())
			panic(fmt.Sprintf("initialize default user: %v", err))
		}
	}
	groupService := &groupsvc.Service{Groups: groupRepo}
	projectService := &projectsvc.Service{Projects: projectRepo, Categories: categoryRepo, Collections: collectionRepo, Interfaces: interfaceRepo}
	interfaceService := &ifacesvc.Service{Interfaces: interfaceRepo, Categories: categoryRepo}
	colService := colsvc.NewService(5*time.Second, projectRepo, collectionRepo, caseRepo, interfaceRepo, tokenRepo)
	wikiService := wikisvc.NewService(wikiRepo, logRepo)
	docService := docsvc.NewService(docsvc.Deps{
		Docs:     docRepo,
		Groups:   groupRepo,
		Projects: projectRepo,
		Wikis:    wikiRepo,
	})
	contractService := contract.NewService(contract.Deps{
		Groups:           groupRepo,
		Projects:         projectRepo,
		Categories:       categoryRepo,
		Interfaces:       interfaceRepo,
		Logs:             logRepo,
		InterfaceService: interfaceService,
	})
	var ecpClient *ecpintegration.ConnectorClient
	if c.Enterprise.Enabled {
		secret := readEnterpriseSecret(c.Enterprise.ConnectorSecretEnv, c.Enterprise.ConnectorSecretFile)
		var err error
		ecpClient, err = ecpintegration.NewConnectorClient(ecpintegration.ClientConfig{
			BaseURL: c.Enterprise.BaseURL, BackchannelBaseURL: c.Enterprise.BackchannelBaseURL,
			AllowedInsecureHosts: c.Enterprise.AllowedInsecureHosts, LocalMode: c.Enterprise.LocalMode,
			ConnectorID: c.Enterprise.ConnectorID, ConnectorSecret: secret,
			EnterpriseID: c.Enterprise.EnterpriseID, ApplicationID: c.Enterprise.ApplicationID, InstanceID: c.Enterprise.InstanceID,
		}, &http.Client{Timeout: 10 * time.Second})
		if err != nil {
			_ = client.Disconnect(context.Background())
			panic(fmt.Sprintf("initialize ECP connector: %v", err))
		}
	}
	ecpAuthorizer := ecpintegration.NewModeAuthorizer(c.Enterprise.Enabled, ecpClient)
	ecpPrincipals := ecpintegration.NewPrincipalResolver(c.Enterprise.Enabled, c.Enterprise.ProductCookieName, ecpClient)
	if c.Enterprise.Enabled {
		productUserLinks, linkErr := persist.NewECPProductUserLinkRepository(db)
		if linkErr != nil {
			_ = client.Disconnect(context.Background())
			panic(fmt.Sprintf("initialize ECP product user links: %v", linkErr))
		}
		ecpPrincipals.SetProductIdentityBridge(ecpintegration.NewProductIdentityBridge(userRepo, productUserLinks))
	}
	var legacyDeadline time.Time
	if c.Enterprise.LegacyAuthDeadline != "" {
		legacyDeadline, _ = time.Parse(time.RFC3339, c.Enterprise.LegacyAuthDeadline)
	}
	legacyAuthPolicy := legacyauth.NewPolicy(legacyauth.Config{EnterpriseEnabled: c.Enterprise.Enabled, CompatibilityEnabled: c.Enterprise.LegacyAuthCompat, CompatibilityDeadline: legacyDeadline, IrreversibleCutoff: c.Enterprise.LegacyAuthCutoff}, nil)
	if c.Enterprise.Enabled && c.Enterprise.LegacyAuthCompat {
		ecpPrincipals.SetLegacyCompatibility(legacyAuthPolicy, legacyauth.NewMigrationResolver(sessionCodec, userRepo, ecpClient))
	}
	ecpResources := ecpintegration.NewResourceProvider(ecpintegration.NewMongoResourceStore(projectRepo, groupRepo), ecpAuthorizer)
	var ecpAuditOutbox *persist.ECPAuditOutboxRepository
	var ecpProjection *ecpintegration.ProjectionService
	var ecpAuditDispatcher *ecpintegration.AuditDispatcher
	var ecpLogin *ecpintegration.LoginFlow
	var ecpKeySets *ecpintegration.KeySetManager
	var ecpCallbacks *ecpintegration.CallbackSecurity
	if c.Enterprise.Enabled {
		ecpAuditOutbox, err = persist.NewECPAuditOutboxRepository(db)
		if err != nil {
			_ = client.Disconnect(context.Background())
			panic(fmt.Sprintf("initialize ECP audit outbox: %v", err))
		}
		ecpAuditDispatcher = ecpintegration.NewAuditDispatcher(ecpAuditOutbox, ecpClient)
		ecpProjectionRepo, projectionErr := persist.NewECPProjectionRepository(db)
		if projectionErr != nil {
			_ = client.Disconnect(context.Background())
			panic(fmt.Sprintf("initialize ECP projection state: %v", projectionErr))
		}
		ecpProjection = ecpintegration.NewProjectionService(ecpProjectionRepo)
		ecpLoginRepo, loginErr := persist.NewECPLoginTransactionRepository(db)
		if loginErr != nil {
			_ = client.Disconnect(context.Background())
			panic(fmt.Sprintf("initialize ECP login transactions: %v", loginErr))
		}
		ecpLogin = ecpintegration.NewLoginFlow(ecpClient, ecpLoginRepo)
		nonceRepo, nonceErr := persist.NewECPDelegationNonceRepository(db)
		if nonceErr != nil {
			_ = client.Disconnect(context.Background())
			panic(fmt.Sprintf("initialize ECP delegation nonce store: %v", nonceErr))
		}
		rootPublicKey, decodeErr := base64.RawURLEncoding.DecodeString(readEnterpriseSecret(c.Enterprise.DelegationRootPublicKeyEnv, c.Enterprise.DelegationRootPublicKeyFile))
		if decodeErr != nil || len(rootPublicKey) != ed25519.PublicKeySize {
			_ = client.Disconnect(context.Background())
			panic("initialize ECP delegation root key: invalid public key")
		}
		keySetRepo, keySetRepoErr := persist.NewECPKeySetRepository(db, c.Enterprise.InstanceID)
		if keySetRepoErr != nil {
			_ = client.Disconnect(context.Background())
			panic(fmt.Sprintf("initialize ECP key-set cache: %v", keySetRepoErr))
		}
		rootFingerprint := c.Enterprise.DelegationRootFingerprint
		if c.Enterprise.DelegationRootFingerprintFile != "" {
			rootFingerprint = readEnterpriseSecret("", c.Enterprise.DelegationRootFingerprintFile)
		}
		ecpKeySets, err = ecpintegration.NewKeySetManager(ed25519.PublicKey(rootPublicKey), rootFingerprint, ecpClient, keySetRepo)
		if err != nil {
			_ = client.Disconnect(context.Background())
			panic(fmt.Sprintf("initialize ECP key-set verifier: %v", err))
		}
		if err = ecpKeySets.Initialize(ctx); err != nil {
			_ = client.Disconnect(context.Background())
			panic(fmt.Sprintf("bootstrap ECP key-set cache: %v", err))
		}
		ecpCallbacks, err = ecpintegration.NewCallbackSecurity(ecpintegration.CallbackSecurityConfig{
			ClientID: c.Enterprise.CallbackClientID, ClientSecret: readEnterpriseSecret(c.Enterprise.CallbackSecretEnv, c.Enterprise.CallbackSecretFile),
			Audience: c.Enterprise.InstanceID, EnterpriseID: c.Enterprise.EnterpriseID, ApplicationID: c.Enterprise.ApplicationID,
			Issuer: c.Enterprise.DelegationIssuer,
		}, ecpKeySets, nonceRepo)
		if err != nil {
			_ = client.Disconnect(context.Background())
			panic(fmt.Sprintf("initialize ECP callback security: %v", err))
		}
	}
	advMockRepo, err := persist.NewAdvancedMockRepository(db, sequences)
	if err != nil {
		_ = client.Disconnect(context.Background())
		panic(fmt.Sprintf("initialize advanced mock repository: %v", err))
	}
	advMockCaseRepo, err := persist.NewAdvancedMockCaseRepository(db, sequences)
	if err != nil {
		_ = client.Disconnect(context.Background())
		panic(fmt.Sprintf("initialize advanced mock case repository: %v", err))
	}
	advMockService := advmocksvc.NewService(advMockRepo, advMockCaseRepo, colService.Script)
	mockDeps := &mockruntime.Dependencies{
		Projects:   projectRepo,
		Interfaces: interfaceRepo,
		Hook:       advMockService,
	}
	return &ServiceContext{
		Config:             c,
		MongoClient:        client,
		MongoDB:            db,
		Sequences:          sequences,
		Users:              userRepo,
		Avatars:            avatarRepo,
		Groups:             groupRepo,
		Projects:           projectRepo,
		Interfaces:         interfaceRepo,
		Categories:         categoryRepo,
		Collections:        collectionRepo,
		Cases:              caseRepo,
		Wikis:              wikiRepo,
		Docs:               docRepo,
		AdvancedMocks:      advMockRepo,
		AdvancedMockCases:  advMockCaseRepo,
		Tokens:             tokenRepo,
		ContractTokens:     contractTokenRepo,
		Follows:            followRepo,
		Logs:               logRepo,
		MockServer:         mockDeps,
		Sessions:           sessionCodec,
		UserService:        userService,
		GroupService:       groupService,
		ProjectService:     projectService,
		InterfaceService:   interfaceService,
		ColService:         colService,
		AdvMockService:     advMockService,
		WikiService:        wikiService,
		DocService:         docService,
		ContractService:    contractService,
		ECPClient:          ecpClient,
		ECPAuthorizer:      ecpAuthorizer,
		ECPPrincipals:      ecpPrincipals,
		ECPResources:       ecpResources,
		ECPAuditOutbox:     ecpAuditOutbox,
		ECPAuditDispatcher: ecpAuditDispatcher,
		ECPProjection:      ecpProjection,
		ECPLifecycle:       ecpintegration.NewLifecycleCache(),
		ECPLogin:           ecpLogin,
		ECPKeySets:         ecpKeySets,
		ECPCallbacks:       ecpCallbacks,
		LegacyAuthPolicy:   legacyAuthPolicy,
	}
}
