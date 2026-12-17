package rules

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestVerifier_TemplatePasses(t *testing.T) {
	// Verify that the template directory in hexag passes all rules cleanly
	templateDir, err := filepath.Abs("../../../../template/internal")
	require.NoError(t, err)

	verifier := NewVerifier()
	err = verifier.VerifyPath(templateDir)
	require.NoError(t, err)

	for _, v := range verifier.Violations() {
		t.Logf("Unexpected violation in template: %s", v.String())
	}
	assert.Empty(t, verifier.Violations(), "template/internal must have 0 violations")
	assert.Greater(t, verifier.FileCount(), 0, "should have checked template files")
}

func TestVerifier_FileNames(t *testing.T) {
	tmpDir := t.TempDir()
	internalDir := filepath.Join(tmpDir, "internal", "services", "user")
	require.NoError(t, os.MkdirAll(internalDir, 0755))

	// Underscore in non-test file
	badFile1 := filepath.Join(internalDir, "user_service.go")
	require.NoError(t, os.WriteFile(badFile1, []byte("package user\n"), 0644))

	// Kebab-case with role suffix
	badFile2 := filepath.Join(internalDir, "user-handler.go")
	require.NoError(t, os.WriteFile(badFile2, []byte("package user\n"), 0644))

	// Uppercase filename
	badFile3 := filepath.Join(internalDir, "User.go")
	require.NoError(t, os.WriteFile(badFile3, []byte("package user\n"), 0644))

	// Allowed test file
	goodTest := filepath.Join(internalDir, "service_test.go")
	require.NoError(t, os.WriteFile(goodTest, []byte("package user\n"), 0644))

	// Allowed role file
	goodFile := filepath.Join(internalDir, "service.go")
	require.NoError(t, os.WriteFile(goodFile, []byte("package user\n"), 0644))

	verifier := NewVerifier()
	err := verifier.VerifyPath(tmpDir)
	require.NoError(t, err)

	violations := verifier.Violations()
	assert.Len(t, violations, 3)

	cats := make([]string, len(violations))
	for i, v := range violations {
		cats[i] = v.Category
	}
	assert.Equal(t, []string{"File Names", "File Names", "File Names"}, cats)
}

func TestVerifier_ServiceStructAndInjections(t *testing.T) {
	tmpDir := t.TempDir()
	serviceDir := filepath.Join(tmpDir, "internal", "services", "order")
	require.NoError(t, os.MkdirAll(serviceDir, 0755))

	content := `package order

import (
	"context"
	servicebase "github.com/king-glitch/hexag/framework/api/service/base"
	hexports "github.com/king-glitch/hexag/framework/ports"
	"example/internal/ports"
)

type Service struct {
	servicebase.ServiceBase
	userRepo     ports.UserRepository
	orderRepo    ports.OrderRepository
	userService  ports.UserService
	txRunner     hexports.TransactionRunner
}

func (s Service) WithUser(u ports.UserService) Service {
	return s
}

func (s Service) DoSomething(ctx context.Context) error {
	if s.us == nil {
		return nil
	}
	return nil
}
`
	filePath := filepath.Join(serviceDir, "service.go")
	require.NoError(t, os.WriteFile(filePath, []byte(content), 0644))

	verifier := NewVerifier()
	err := verifier.VerifyPath(tmpDir)
	require.NoError(t, err)

	violations := verifier.Violations()
	// Violations expected:
	// 1. Storing TransactionRunner on service struct
	// 2. Repository named 'userRepo' instead of 'repository'
	// 3. Repository named 'orderRepo' instead of 'repository'
	// 4. Sibling service named 'userService' instead of 'us'
	// 5. Multiple repositories on service struct
	// 6. Setter injection WithUser
	// 7. Nil check on s.us
	assert.GreaterOrEqual(t, len(violations), 5)
}

func TestVerifier_Collections(t *testing.T) {
	tmpDir := t.TempDir()
	dbDir := filepath.Join(tmpDir, "internal", "adapters", "database", "mongo", "user")
	require.NoError(t, os.MkdirAll(dbDir, 0755))

	content := `package user

import (
	"go.mongodb.org/mongo-driver/v2/mongo"
)

const CollectionName = "users"

func New(db *mongo.Database) {
	col := db.Collection("users")
	_ = col
}
`
	filePath := filepath.Join(dbDir, "repository.go")
	require.NoError(t, os.WriteFile(filePath, []byte(content), 0644))

	verifier := NewVerifier()
	err := verifier.VerifyPath(tmpDir)
	require.NoError(t, err)

	violations := verifier.Violations()
	// Expected:
	// 1. Hardcoded collection name string "users"
	// 2. CollectionName constant definition
	assert.GreaterOrEqual(t, len(violations), 2)
}

func TestVerifier_Sentinels(t *testing.T) {
	tmpDir := t.TempDir()
	pkgDir := filepath.Join(tmpDir, "internal", "services", "user")
	require.NoError(t, os.MkdirAll(pkgDir, 0755))

	content := `package user

import (
	"errors"
	"example/internal/ports"
)

func Check(err error) {
	if err == ports.ErrNotFound {
		return
	}
	if err != ports.ErrUserExists {
		return
	}
	switch err {
	case ports.ErrNotFound:
		return
	}
}
`
	filePath := filepath.Join(pkgDir, "service.go")
	require.NoError(t, os.WriteFile(filePath, []byte(content), 0644))

	verifier := NewVerifier()
	err := verifier.VerifyPath(tmpDir)
	require.NoError(t, err)

	violations := verifier.Violations()
	// Expected:
	// 1. err == ports.ErrNotFound
	// 2. err != ports.ErrUserExists
	// 3. switch err { case ports.ErrNotFound: }
	assert.Len(t, violations, 3)
}

func TestVerifier_HTTPHandlers(t *testing.T) {
	tmpDir := t.TempDir()
	endpointDir := filepath.Join(tmpDir, "internal", "adapters", "endpoint", "fiber", "routes")
	require.NoError(t, os.MkdirAll(endpointDir, 0755))

	content := `package routes

import (
	"time"
	"github.com/gofiber/fiber/v3"
)

type EmptyResponse struct{}

type UserHandler struct{}

func (h UserHandler) unexported(c fiber.Ctx) error {
	_ = time.Now()
	page := c.Query("page")
	_ = page
	return nil
}
`
	filePath := filepath.Join(endpointDir, "user.go")
	require.NoError(t, os.WriteFile(filePath, []byte(content), 0644))

	verifier := NewVerifier()
	err := verifier.VerifyPath(tmpDir)
	require.NoError(t, err)

	violations := verifier.Violations()
	// Expected:
	// 1. EmptyResponse struct
	// 2. unexported handler method
	// 3. c.Query("page")
	// Note: time.Now() is checked dynamically per-function, not by directory.
	// Single time.Now() in a function without time.Time param is allowed.
	assert.Len(t, violations, 3)
}

func TestVerifier_Enums(t *testing.T) {
	tmpDir := t.TempDir()
	portsDir := filepath.Join(tmpDir, "internal", "ports")
	require.NoError(t, os.MkdirAll(portsDir, 0755))

	content := `package ports

type Status string

const (
	StatusActive  Status = "active"
	StatusPending Status = "pending"
)

type Role string

const (
	RoleAdmin Role = "admin"
	RoleUser  Role = "user"
	RoleGuest Role = "guest"
)

func (r Role) IsValid() bool {
	return r == RoleAdmin || r == RoleUser
}
`
	filePath := filepath.Join(portsDir, "enum.go")
	require.NoError(t, os.WriteFile(filePath, []byte(content), 0644))

	verifier := NewVerifier()
	err := verifier.VerifyPath(tmpDir)
	require.NoError(t, err)

	violations := verifier.Violations()
	// Expected:
	// 1. Status does NOT implement IsValid() bool -> violation!
	// 2. Role implements IsValid() bool, but misses RoleGuest -> violation!
	require.Len(t, violations, 2)
	assert.Equal(t, "Enums", violations[0].Category)
	assert.Equal(t, "Enums", violations[1].Category)
	descJoined := violations[0].Description + " " + violations[1].Description
	assert.Contains(t, descJoined, "Status")
	assert.Contains(t, descJoined, "RoleGuest")
}

func TestVerifier_OneofValidation(t *testing.T) {
	tmpDir := t.TempDir()
	routesDir := filepath.Join(tmpDir, "internal", "adapters", "endpoint", "fiber", "routes")
	require.NoError(t, os.MkdirAll(routesDir, 0755))

	content := `package routes

type CreateUserRequest struct {
	Name   string ` + "`json:\"name\" validate:\"required\"`" + `
	Status string ` + "`json:\"status\" validate:\"required,oneof=active pending\"`" + `
}
`
	filePath := filepath.Join(routesDir, "user.go")
	require.NoError(t, os.WriteFile(filePath, []byte(content), 0644))

	verifier := NewVerifier()
	err := verifier.VerifyPath(tmpDir)
	require.NoError(t, err)

	violations := verifier.Violations()
	// Expected:
	// oneof= in request struct -> violation!
	require.Len(t, violations, 1)
	assert.Equal(t, "Validation", violations[0].Category)
	assert.Contains(t, violations[0].Description, "Status")
	assert.Contains(t, violations[0].Description, "oneof=")
}

func TestVerifier_TestFileExclusion(t *testing.T) {
	tmpDir := t.TempDir()
	pkgDir := filepath.Join(tmpDir, "internal", "services", "user")
	require.NoError(t, os.MkdirAll(pkgDir, 0755))

	// Test files (ending in _test.go) are excluded from verification
	testFile := filepath.Join(pkgDir, "live_party_test.go")
	require.NoError(t, os.WriteFile(testFile, []byte("package user\n"), 0644))

	verifier := NewVerifier()
	err := verifier.VerifyPath(tmpDir)
	require.NoError(t, err)

	assert.Empty(t, verifier.Violations(), "test files should be excluded from verification")
}

func TestVerifier_DepsStructAndFieldAccess(t *testing.T) {
	tmpDir := t.TempDir()
	runnerDir := filepath.Join(tmpDir, "internal", "runner")
	require.NoError(t, os.MkdirAll(runnerDir, 0755))

	content := `package runner

import (
	"context"
	"time"
	"example/internal/ports"
)

type Deps struct {
	AccountService       ports.GameAccountService
	CreditService        ports.CreditService
	ConnectionRepository ports.BotConnectionRepository
	RunRepository        ports.BotRunRepository
	ClientVersion        string
	HeartbeatEvery       time.Duration
}

type Runner struct {
	deps Deps
}

func (r Runner) Execute(ctx context.Context) error {
	// Direct field access to repository on s.deps
	_ = r.deps.ConnectionRepository

	// Direct field access to service on s.deps
	_ = r.deps.CreditService

	// Direct field access on local deps variable
	var d Deps
	_ = d.ConnectionRepository

	// Abbreviated repo field access
	_ = r.deps.ConnectionRepo

	// Getter method call without Get prefix
	_ = r.deps.ConnectionRepository()

	return nil
}
`
	filePath := filepath.Join(runnerDir, "runner.go")
	require.NoError(t, os.WriteFile(filePath, []byte(content), 0644))

	verifier := NewVerifier()
	err := verifier.VerifyPath(tmpDir)
	require.NoError(t, err)

	violations := verifier.Violations()
	// Violations expected:
	// 1. Deps.AccountService exported service field
	// 2. Deps.CreditService exported service field
	// 3. Deps.ConnectionRepository exported repo field
	// 4. Deps.RunRepository exported repo field
	// 5. r.deps.ConnectionRepository direct field access
	// 6. r.deps.CreditService direct field access
	// 7. d.ConnectionRepository direct field access
	// 8. r.deps.ConnectionRepo abbreviated direct field access
	// 9. r.deps.ConnectionRepository() missing Get prefix
	assert.GreaterOrEqual(t, len(violations), 8)

	foundExportedService := false
	foundExportedRepo := false
	foundDirectRepoAccess := false
	foundDirectServiceAccess := false
	foundMissingGetCall := false

	for _, v := range violations {
		if v.Category == "Sibling Services" && assert.ObjectsAreEqual(v.Contract, "Service interface fields on structs must be unexported lowercase acronyms (e.g. 'cs ports.CreditService').") {
			foundExportedService = true
		}
		if v.Category == "Dependencies" && assert.ObjectsAreEqual(v.Contract, "Repository fields on structs must be unexported; direct external access to repository struct fields is forbidden.") {
			foundExportedRepo = true
		}
		if v.Category == "Dependencies" && assert.ObjectsAreEqual(v.Contract, "Interface-based dependencies use full-word getter methods; direct struct field access to repository fields is forbidden.") {
			foundDirectRepoAccess = true
		}
		if v.Category == "Sibling Services" && assert.ObjectsAreEqual(v.Contract, "Injected sibling services must be stored in unexported acronym fields (e.g. 's.cs') on service structs or accessed via getter methods (e.g. 'GetCreditService()'); direct struct field access to service full names is forbidden.") {
			foundDirectServiceAccess = true
		}
		if v.Category == "Dependencies" && assert.ObjectsAreEqual(v.Contract, "Interface-based dependencies use full-word getter methods starting with 'Get' (e.g. GetConnectionRepository()).") {
			foundMissingGetCall = true
		}
	}

	assert.True(t, foundExportedService, "should flag exported service field in Deps")
	assert.True(t, foundExportedRepo, "should flag exported repo field in Deps")
	assert.True(t, foundDirectRepoAccess, "should flag direct repo field access")
	assert.True(t, foundDirectServiceAccess, "should flag direct service field access")
	assert.True(t, foundMissingGetCall, "should flag getter call without Get prefix")
}

func TestVerifier_ConstructorParameters(t *testing.T) {
	tmpDir := t.TempDir()
	serviceDir := filepath.Join(tmpDir, "internal", "services", "user")
	require.NoError(t, os.MkdirAll(serviceDir, 0755))

	content := `package user

import (
	"example/internal/ports"
)

type Service struct {
	repository ports.UserRepository
	cs         ports.CreditService
}

func NewService(
	ctx ports.ServiceContext,
	repo ports.UserRepository,
	creditService ports.CreditService,
) ports.UserService {
	return Service{
		repository: repo,
		cs:         creditService,
	}
}
`
	filePath := filepath.Join(serviceDir, "service.go")
	require.NoError(t, os.WriteFile(filePath, []byte(content), 0644))

	verifier := NewVerifier()
	err := verifier.VerifyPath(tmpDir)
	require.NoError(t, err)

	violations := verifier.Violations()
	// Expected:
	// 1. Parameter 'repo' instead of 'repository'
	// 2. Parameter 'creditService' instead of 'cs'
	require.Len(t, violations, 2)
	assert.Contains(t, violations[0].Description, "repo")
	assert.Contains(t, violations[1].Description, "creditService")
}

func TestVerifier_HandlerServiceAcronym(t *testing.T) {
	tmpDir := t.TempDir()
	routesDir := filepath.Join(tmpDir, "internal", "adapters", "endpoint", "fiber", "routes")
	require.NoError(t, os.MkdirAll(routesDir, 0755))

	// Invalid handler: uses 'connectionService' field instead of 'bcs' and calls 'h.connectionService'
	invalidContent := `package routes

import (
	"example/internal/ports"
	"github.com/gofiber/fiber/v3"
)

type ConnectionHandler struct {
	connectionService ports.BotConnectionService
}

func NewConnectionHandler(connectionService ports.BotConnectionService) ConnectionHandler {
	return ConnectionHandler{connectionService: connectionService}
}

func (h ConnectionHandler) Connect(c fiber.Ctx) error {
	return h.connectionService.Connect(c.RequestCtx())
}
`
	filePath := filepath.Join(routesDir, "connection.go")
	require.NoError(t, os.WriteFile(filePath, []byte(invalidContent), 0644))

	verifier := NewVerifier()
	err := verifier.VerifyPath(tmpDir)
	require.NoError(t, err)

	violations := verifier.Violations()
	// Expected:
	// 1. Service field 'connectionService' on struct 'ConnectionHandler' must be acronym 'bcs'
	// 2. Direct struct field access to service 'connectionService' is forbidden
	require.Len(t, violations, 2)
	assert.Equal(t, "Sibling Services", violations[0].Category)
	assert.Contains(t, violations[0].Description, "connectionService")
	assert.Contains(t, violations[0].Description, "bcs")
	assert.Equal(t, "Sibling Services", violations[1].Category)
	assert.Contains(t, violations[1].Description, "connectionService")

	// Now test valid handler: uses 'bcs ports.BotConnectionService' and 'h.bcs.Connect(...)'
	validContent := `package routes

import (
	"example/internal/ports"
	"github.com/gofiber/fiber/v3"
)

type ConnectionHandler struct {
	bcs ports.BotConnectionService
}

func NewConnectionHandler(bcs ports.BotConnectionService) ConnectionHandler {
	return ConnectionHandler{bcs: bcs}
}

func (h ConnectionHandler) Connect(c fiber.Ctx) error {
	return h.bcs.Connect(c.RequestCtx())
}
`
	require.NoError(t, os.WriteFile(filePath, []byte(validContent), 0644))

	verifierValid := NewVerifier()
	err = verifierValid.VerifyPath(tmpDir)
	require.NoError(t, err)
	assert.Empty(t, verifierValid.Violations())
}

func TestVerifier_DependencyNilChecksAndErrorSuppression(t *testing.T) {
	tmpDir := t.TempDir()
	adapterDir := filepath.Join(tmpDir, "internal", "adapters", "game", "runtime")
	require.NoError(t, os.MkdirAll(adapterDir, 0755))

	// Invalid code violating two rules:
	// 1. Nil check on injected repository: 'if t.brr != nil'
	// 2. Discarding errors on dependency calls: '_ = t.brr.UpdateStats(...)', '_ = t.brr.MarkEnded(...)'
	// Note: time.Now() in adapters is legitimate (background work = transport boundary)
	invalidContent := `package runtime

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"example/internal/ports"
)

type taskSlot struct {
	brr ports.BotRunRepository
}

func (t *taskSlot) Teardown(ctx context.Context, id bson.ObjectID) {
	if t.brr != nil {
		now := time.Now()
		_ = t.brr.UpdateStats(ctx, id, now)
		_ = t.brr.MarkEnded(ctx, id, now)
	}
}
`
	filePath := filepath.Join(adapterDir, "task.go")
	require.NoError(t, os.WriteFile(filePath, []byte(invalidContent), 0644))

	verifier := NewVerifier()
	err := verifier.VerifyPath(tmpDir)
	require.NoError(t, err)

	violations := verifier.Violations()
	require.Len(t, violations, 3)

	// Violation 1: Nil check on t.brr
	assert.Equal(t, "Dependencies", violations[0].Category)
	assert.Contains(t, violations[0].Description, "t.brr")

	// Violation 2: Discarding UpdateStats error
	assert.Equal(t, "Errors", violations[1].Category)
	assert.Contains(t, violations[1].Description, "t.brr.UpdateStats(...)")

	// Violation 3: Discarding MarkEnded error
	assert.Equal(t, "Errors", violations[2].Category)
	assert.Contains(t, violations[2].Description, "t.brr.MarkEnded(...)")
}

func TestVerifier_ExplicitErrorSuppression(t *testing.T) {
	tmpDir := t.TempDir()
	svcDir := filepath.Join(tmpDir, "internal", "services", "user")
	require.NoError(t, os.MkdirAll(svcDir, 0755))

	content := `package user

import (
	"errors"
)

func DoWork() {
	err := errors.New("something went wrong")
	_ = err
}
`
	filePath := filepath.Join(svcDir, "service.go")
	require.NoError(t, os.WriteFile(filePath, []byte(content), 0644))

	verifier := NewVerifier()
	err := verifier.VerifyPath(tmpDir)
	require.NoError(t, err)

	violations := verifier.Violations()
	require.Len(t, violations, 1)
	assert.Equal(t, "Errors", violations[0].Category)
	assert.Contains(t, violations[0].Description, "Discarding error 'err'")
}

func TestVerifier_DisambiguatedServiceAcronyms(t *testing.T) {
	tmpDir := t.TempDir()
	routesDir := filepath.Join(tmpDir, "internal", "adapters", "endpoint", "fiber", "routes")
	require.NoError(t, os.MkdirAll(routesDir, 0755))

	content := `package routes

import (
	"example/internal/ports"
)

type UserHandler struct {
	us  ports.UserService
	as  ports.AuthenticationService
	ss  ports.SubscriptionService
	bos ports.BountyService
	sgs ports.SuggestionService
	aus ports.AuditService
}
`
	filePath := filepath.Join(routesDir, "user.go")
	require.NoError(t, os.WriteFile(filePath, []byte(content), 0644))

	verifier := NewVerifier()
	err := verifier.VerifyPath(tmpDir)
	require.NoError(t, err)

	assert.Empty(t, verifier.Violations())
}

func TestVerifier_DynamicTimeNow(t *testing.T) {
	t.Run("time.Now in function with time.Time param is violation", func(t *testing.T) {
		tmpDir := t.TempDir()
		svcDir := filepath.Join(tmpDir, "internal", "services", "user")
		require.NoError(t, os.MkdirAll(svcDir, 0755))

		content := `package user

import "time"

type Service struct{}

func (s Service) DoWork(ctx interface{}, at time.Time) {
	_ = time.Now()
}
`
		filePath := filepath.Join(svcDir, "service.go")
		require.NoError(t, os.WriteFile(filePath, []byte(content), 0644))

		verifier := NewVerifier()
		err := verifier.VerifyPath(tmpDir)
		require.NoError(t, err)

		violations := verifier.Violations()
		timeViolations := filterByCategory(violations, "Time Handling")
		require.Len(t, timeViolations, 1)
		assert.Contains(t, timeViolations[0].Description, "already has a time.Time parameter")
	})

	t.Run("multiple time.Now without time param is violation", func(t *testing.T) {
		tmpDir := t.TempDir()
		adapterDir := filepath.Join(tmpDir, "internal", "adapters", "game", "runtime")
		require.NoError(t, os.MkdirAll(adapterDir, 0755))

		content := `package runtime

import "time"

type runner struct{}

func (r *runner) loop() {
	t1 := time.Now()
	_ = t1
	t2 := time.Now()
	_ = t2
	t3 := time.Now()
	_ = t3
}
`
		filePath := filepath.Join(adapterDir, "runner.go")
		require.NoError(t, os.WriteFile(filePath, []byte(content), 0644))

		verifier := NewVerifier()
		err := verifier.VerifyPath(tmpDir)
		require.NoError(t, err)

		violations := verifier.Violations()
		timeViolations := filterByCategory(violations, "Time Handling")
		require.Len(t, timeViolations, 2)
		assert.Contains(t, timeViolations[0].Description, "Multiple time.Now() calls")
		assert.Contains(t, timeViolations[1].Description, "Multiple time.Now() calls")
	})

	t.Run("single time.Now without time param is OK", func(t *testing.T) {
		tmpDir := t.TempDir()
		adapterDir := filepath.Join(tmpDir, "internal", "adapters", "game", "runtime")
		require.NoError(t, os.MkdirAll(adapterDir, 0755))

		content := `package runtime

import "time"

type runner struct{}

func (r *runner) tick() {
	now := time.Now()
	_ = now
}
`
		filePath := filepath.Join(adapterDir, "runner.go")
		require.NoError(t, os.WriteFile(filePath, []byte(content), 0644))

		verifier := NewVerifier()
		err := verifier.VerifyPath(tmpDir)
		require.NoError(t, err)

		timeViolations := filterByCategory(verifier.Violations(), "Time Handling")
		assert.Empty(t, timeViolations)
	})

	t.Run("adapter function with time.Time param and time.Now is still caught", func(t *testing.T) {
		tmpDir := t.TempDir()
		adapterDir := filepath.Join(tmpDir, "internal", "adapters", "queue")
		require.NoError(t, os.MkdirAll(adapterDir, 0755))

		content := `package queue

import "time"

type dispatcher struct{}

func (d *dispatcher) dispatch(at time.Time) {
	now := time.Now()
	_ = now
}
`
		filePath := filepath.Join(adapterDir, "dispatcher.go")
		require.NoError(t, os.WriteFile(filePath, []byte(content), 0644))

		verifier := NewVerifier()
		err := verifier.VerifyPath(tmpDir)
		require.NoError(t, err)

		violations := verifier.Violations()
		timeViolations := filterByCategory(violations, "Time Handling")
		require.Len(t, timeViolations, 1)
		assert.Contains(t, timeViolations[0].Description, "already has a time.Time parameter")
	})
}

func filterByCategory(violations []Violation, category string) []Violation {
	var result []Violation
	for _, v := range violations {
		if v.Category == category {
			result = append(result, v)
		}
	}
	return result
}

func TestVerifier_StructAccessorConsistency(t *testing.T) {
	t.Run("struct with getters and exported fields is violation", func(t *testing.T) {
		tmpDir := t.TempDir()
		dir := filepath.Join(tmpDir, "internal", "adapters", "game", "runtime")
		require.NoError(t, os.MkdirAll(dir, 0755))

		content := `package runtime

import "example/internal/ports"

type Deps struct {
	gas         ports.GameAccountService
	LoginClient ports.GameLoginClient
	ClientVersion string
}

func (d Deps) GetAccountService() ports.GameAccountService { return d.gas }
`
		require.NoError(t, os.WriteFile(filepath.Join(dir, "runner.go"), []byte(content), 0644))

		verifier := NewVerifier()
		require.NoError(t, verifier.VerifyPath(tmpDir))

		v := filterByCategory(verifier.Violations(), "Struct Accessor Consistency")
		require.Len(t, v, 2)
		assert.Contains(t, v[0].Description, "LoginClient")
		assert.Contains(t, v[1].Description, "ClientVersion")
	})

	t.Run("struct with getters and all unexported fields is OK", func(t *testing.T) {
		tmpDir := t.TempDir()
		dir := filepath.Join(tmpDir, "internal", "adapters", "game", "runtime")
		require.NoError(t, os.MkdirAll(dir, 0755))

		content := `package runtime

import "example/internal/ports"

type Deps struct {
	gas ports.GameAccountService
	cs  ports.CreditService
}

func (d Deps) GetAccountService() ports.GameAccountService { return d.gas }
func (d Deps) GetCreditService() ports.CreditService       { return d.cs }
`
		require.NoError(t, os.WriteFile(filepath.Join(dir, "runner.go"), []byte(content), 0644))

		verifier := NewVerifier()
		require.NoError(t, verifier.VerifyPath(tmpDir))

		v := filterByCategory(verifier.Violations(), "Struct Accessor Consistency")
		assert.Empty(t, v)
	})

	t.Run("struct with no getters and exported fields is OK (pure data struct)", func(t *testing.T) {
		tmpDir := t.TempDir()
		dir := filepath.Join(tmpDir, "internal", "adapters", "game", "runtime", "core")
		require.NoError(t, os.MkdirAll(dir, 0755))

		content := `package core

type HuntArgs struct {
	Map     string
	Monster string
	Item    string
	Quantity int
}
`
		require.NoError(t, os.WriteFile(filepath.Join(dir, "combat.go"), []byte(content), 0644))

		verifier := NewVerifier()
		require.NoError(t, verifier.VerifyPath(tmpDir))

		v := filterByCategory(verifier.Violations(), "Struct Accessor Consistency")
		assert.Empty(t, v)
	})

	t.Run("embedded fields are not flagged", func(t *testing.T) {
		tmpDir := t.TempDir()
		dir := filepath.Join(tmpDir, "internal", "services", "user")
		require.NoError(t, os.MkdirAll(dir, 0755))

		content := `package user

import (
	"example/internal/ports"
	"example/framework/api/service/base"
)

type Service struct {
	base.ServiceBase
	repository ports.UserRepository
}

func (s Service) GetSomething() ports.UserRepository { return s.repository }
`
		require.NoError(t, os.WriteFile(filepath.Join(dir, "service.go"), []byte(content), 0644))

		verifier := NewVerifier()
		require.NoError(t, verifier.VerifyPath(tmpDir))

		v := filterByCategory(verifier.Violations(), "Struct Accessor Consistency")
		assert.Empty(t, v)
	})

	t.Run("func-type field in struct with getters is violation", func(t *testing.T) {
		tmpDir := t.TempDir()
		dir := filepath.Join(tmpDir, "internal", "adapters", "game", "runtime")
		require.NoError(t, os.MkdirAll(dir, 0755))

		content := `package runtime

import (
	"context"
	"time"
	"example/internal/ports"
)

type Deps struct {
	gas          ports.GameAccountService
	OnPartyJoined func(ctx context.Context, at time.Time)
	LookupPlayer  func(username string) bool
}

func (d Deps) GetAccountService() ports.GameAccountService { return d.gas }
`
		require.NoError(t, os.WriteFile(filepath.Join(dir, "runner.go"), []byte(content), 0644))

		verifier := NewVerifier()
		require.NoError(t, verifier.VerifyPath(tmpDir))

		v := filterByCategory(verifier.Violations(), "Struct Accessor Consistency")
		require.Len(t, v, 4) // 2 exported + 2 func
		funcViolations := filterByDescription(v, "raw function type")
		require.Len(t, funcViolations, 2)
		assert.Contains(t, funcViolations[0].Description, "OnPartyJoined")
		assert.Contains(t, funcViolations[1].Description, "LookupPlayer")
	})

	t.Run("concrete local pointer field in struct with getters is violation", func(t *testing.T) {
		tmpDir := t.TempDir()
		dir := filepath.Join(tmpDir, "internal", "adapters", "game", "runtime")
		require.NoError(t, os.MkdirAll(dir, 0755))

		content := `package runtime

import "example/internal/ports"

type partyHub struct{}
type Bus struct{}

type Deps struct {
	gas   ports.GameAccountService
	party *partyHub
	bus   *Bus
}

func (d Deps) GetAccountService() ports.GameAccountService { return d.gas }
`
		require.NoError(t, os.WriteFile(filepath.Join(dir, "runner.go"), []byte(content), 0644))

		verifier := NewVerifier()
		require.NoError(t, verifier.VerifyPath(tmpDir))

		v := filterByCategory(verifier.Violations(), "Struct Accessor Consistency")
		ptrViolations := filterByDescription(v, "concrete pointer")
		require.Len(t, ptrViolations, 2)
		assert.Contains(t, ptrViolations[0].Description, "party")
		assert.Contains(t, ptrViolations[1].Description, "bus")
	})
}

func filterByDescription(violations []Violation, substring string) []Violation {
	var result []Violation
	for _, v := range violations {
		if strings.Contains(v.Description, substring) {
			result = append(result, v)
		}
	}
	return result
}

func TestVerifier_LocalSentinelErrors(t *testing.T) {
	t.Run("var err = errors.New in adapters is violation", func(t *testing.T) {
		tmpDir := t.TempDir()
		dir := filepath.Join(tmpDir, "internal", "adapters", "game", "runtime")
		require.NoError(t, os.MkdirAll(dir, 0755))

		content := `package runtime

import "errors"

var errNeedsRelogin = errors.New("game connection needs relogin")
`
		require.NoError(t, os.WriteFile(filepath.Join(dir, "runner.go"), []byte(content), 0644))

		verifier := NewVerifier()
		require.NoError(t, verifier.VerifyPath(tmpDir))

		v := filterByCategory(verifier.Violations(), "Sentinels")
		require.Len(t, v, 1)
		assert.Contains(t, v[0].Description, "errNeedsRelogin")
		assert.Contains(t, v[0].Suggestion, "ports.ErrNeedsRelogin")
	})

	t.Run("var Err = errors.New in ports is allowed", func(t *testing.T) {
		tmpDir := t.TempDir()
		dir := filepath.Join(tmpDir, "internal", "ports")
		require.NoError(t, os.MkdirAll(dir, 0755))

		content := `package ports

import "errors"

var ErrUserNotFound = errors.New("user not found")
`
		require.NoError(t, os.WriteFile(filepath.Join(dir, "errors.go"), []byte(content), 0644))

		verifier := NewVerifier()
		require.NoError(t, verifier.VerifyPath(tmpDir))

		v := filterByCategory(verifier.Violations(), "Sentinels")
		assert.Empty(t, v)
	})
}

func TestVerifier_ConstantsLocation(t *testing.T) {
	t.Run("const in adapters is violation", func(t *testing.T) {
		tmpDir := t.TempDir()
		dir := filepath.Join(tmpDir, "internal", "adapters", "game", "runtime")
		require.NoError(t, os.MkdirAll(dir, 0755))

		content := `package runtime

import "time"

const (
	loadTimeout = 30 * time.Second
	maxRelogins = 3
)
`
		require.NoError(t, os.WriteFile(filepath.Join(dir, "runner.go"), []byte(content), 0644))

		verifier := NewVerifier()
		require.NoError(t, verifier.VerifyPath(tmpDir))

		v := filterByCategory(verifier.Violations(), "Constants")
		require.Len(t, v, 2)
		assert.Contains(t, v[0].Description, "loadTimeout")
		assert.Contains(t, v[1].Description, "maxRelogins")
	})

	t.Run("const in internal/core/constant is allowed", func(t *testing.T) {
		tmpDir := t.TempDir()
		dir := filepath.Join(tmpDir, "internal", "core", "constant")
		require.NoError(t, os.MkdirAll(dir, 0755))

		content := `package constant

const (
	KeyAuthenticatedUserID = "authenticated_user_id"
	MaxAttempts            = 5
)
`
		require.NoError(t, os.WriteFile(filepath.Join(dir, "constant.go"), []byte(content), 0644))

		verifier := NewVerifier()
		require.NoError(t, verifier.VerifyPath(tmpDir))

		v := filterByCategory(verifier.Violations(), "Constants")
		assert.Empty(t, v)
	})

	t.Run("const in internal/ports is allowed", func(t *testing.T) {
		tmpDir := t.TempDir()
		dir := filepath.Join(tmpDir, "internal", "ports")
		require.NoError(t, os.MkdirAll(dir, 0755))

		content := `package ports

type Status string

const (
	StatusActive Status = "active"
)

func (s Status) IsValid() bool {
	return s == StatusActive
}
`
		require.NoError(t, os.WriteFile(filepath.Join(dir, "enum.go"), []byte(content), 0644))

		verifier := NewVerifier()
		require.NoError(t, verifier.VerifyPath(tmpDir))

		v := filterByCategory(verifier.Violations(), "Constants")
		assert.Empty(t, v)
	})
}

func TestVerifier_EnumsOutsidePorts(t *testing.T) {
	t.Run("typed enum defined outside ports is violation under Enums", func(t *testing.T) {
		tmpDir := t.TempDir()
		dir := filepath.Join(tmpDir, "internal", "core", "domain", "game")
		require.NoError(t, os.MkdirAll(dir, 0755))

		content := `package game

type EventKind string

const (
	EventPlayerInit  EventKind = "player_init"
	EventPlayersInit EventKind = "players_init"
)
`
		require.NoError(t, os.WriteFile(filepath.Join(dir, "decode.go"), []byte(content), 0644))

		verifier := NewVerifier()
		require.NoError(t, verifier.VerifyPath(tmpDir))

		// Should NOT be categorized as Constants
		constViolations := filterByCategory(verifier.Violations(), "Constants")
		assert.Empty(t, constViolations)

		// MUST be categorized as Enums
		enumViolations := filterByCategory(verifier.Violations(), "Enums")
		require.Len(t, enumViolations, 2)
		assert.Contains(t, enumViolations[0].Description, "EventKind")
		assert.Contains(t, enumViolations[0].Description, "EventPlayerInit")
		assert.Contains(t, enumViolations[0].Suggestion, "internal/ports/enum.go")
	})
}

func TestVerifier_ExternalServiceFieldAndSelector(t *testing.T) {
	t.Run("external package service in adapter struct is not flagged as sibling service", func(t *testing.T) {
		tmpDir := t.TempDir()
		dir := filepath.Join(tmpDir, "internal", "adapters", "google-sheet")
		require.NoError(t, os.MkdirAll(dir, 0755))

		content := `package googlesheet

import (
	"google.golang.org/api/sheets/v4"
)

type Adapter struct {
	s *sheets.Service
}
`
		require.NoError(t, os.WriteFile(filepath.Join(dir, "adapter.go"), []byte(content), 0644))

		verifier := NewVerifier()
		require.NoError(t, verifier.VerifyPath(tmpDir))

		siblingViolations := filterByCategory(verifier.Violations(), "Sibling Services")
		assert.Empty(t, siblingViolations, "external *sheets.Service must not be flagged as a sibling service")
	})
}

func TestVerifier_StructFieldNilComparisonNotSentinel(t *testing.T) {
	t.Run("body.Response.Error != nil comparison is not flagged as sentinel", func(t *testing.T) {
		tmpDir := t.TempDir()
		dir := filepath.Join(tmpDir, "internal", "adapters", "steam", "api")
		require.NoError(t, os.MkdirAll(dir, 0755))

		content := `package api

type ResponseWrapper struct {
	Response struct {
		Error *string
	}
}

func Check(body ResponseWrapper) bool {
	if body.Response.Error != nil {
		return false
	}
	return true
}
`
		require.NoError(t, os.WriteFile(filepath.Join(dir, "client.go"), []byte(content), 0644))

		verifier := NewVerifier()
		require.NoError(t, verifier.VerifyPath(tmpDir))

		sentinelViolations := filterByCategory(verifier.Violations(), "Sentinels")
		assert.Empty(t, sentinelViolations, "body.Response.Error != nil must not be flagged as a sentinel comparison")
	})
}




func TestVerifier_AddErrorChaining(t *testing.T) {
	tmpDir := t.TempDir()
	pkgDir := filepath.Join(tmpDir, "internal", "services", "user")
	require.NoError(t, os.MkdirAll(pkgDir, 0755))

	content := `package user

import serviceerrors "github.com/king-glitch/hexag/framework/api/service/errors"

func Bad(serr *serviceerrors.ServiceError) *serviceerrors.ServiceError {
	serr.AddError("email", "invalid", nil)
	serr.AddError("age", "too young", nil).AddError("name", "required", nil)
	return serr
}

func Good(serr *serviceerrors.ServiceError, fields []string) *serviceerrors.ServiceError {
	for _, f := range fields {
		serr = serr.AddError(f, "required", nil)
	}
	return serr.AddError("email", "invalid", nil).AddError("age", "too young", nil)
}
`
	require.NoError(t, os.WriteFile(filepath.Join(pkgDir, "service.go"), []byte(content), 0644))

	verifier := NewVerifier()
	require.NoError(t, verifier.VerifyPath(tmpDir))

	var chaining int
	for _, violation := range verifier.Violations() {
		if strings.Contains(violation.Description, "AddError") {
			chaining++
		}
	}
	assert.Equal(t, 2, chaining)
}

func TestVerifier_RawStringComparisons(t *testing.T) {
	tmpDir := t.TempDir()
	pkgDir := filepath.Join(tmpDir, "internal", "services", "job")
	require.NoError(t, os.MkdirAll(pkgDir, 0755))

	content := `package job

import "example/internal/ports"

func Bad(job ports.JobModel) bool {
	switch job.Type {
	case "audit-logs", "cleanup":
		return true
	}
	return job.Name == "nightly" || "x" != job.Name
}

func Good(job ports.JobModel) bool {
	switch job.Type {
	case ports.JobTypeAuditLogs:
		return true
	}
	return job.Name == "" || job.Type != ports.JobTypeCleanup
}
`
	require.NoError(t, os.WriteFile(filepath.Join(pkgDir, "service.go"), []byte(content), 0644))

	verifier := NewVerifier()
	require.NoError(t, verifier.VerifyPath(tmpDir))

	var raw int
	for _, violation := range verifier.Violations() {
		if strings.Contains(violation.Description, "Hardcoded string literal") {
			raw++
		}
	}
	assert.Equal(t, 4, raw)
}

func TestVerifier_SQLAntValidAndInvalid(t *testing.T) {
	tmpDir := t.TempDir()
	portsDir := filepath.Join(tmpDir, "internal", "ports")
	repoDir := filepath.Join(tmpDir, "internal", "adapters", "database", "postgres", "repository", "example")
	require.NoError(t, os.MkdirAll(portsDir, 0755))
	require.NoError(t, os.MkdirAll(repoDir, 0755))

	domainSrc := `package ports

import "github.com/skudra-go/ant"

type Example struct {
	ant.Base
	Name string
}

var Examples = ant.Fields[Example]()
`
	require.NoError(t, os.WriteFile(filepath.Join(portsDir, "domain.go"), []byte(domainSrc), 0644))

	validRepoSrc := `package example

import (
	"context"
	"example/internal/ports"
	"github.com/skudra-go/ant"
)

type Repository struct {
	db any
}

func (r Repository) Get(ctx context.Context, id int64) (ports.Example, error) {
	_ = ant.Eq(&ports.Examples.ID, id)
	return ports.Example{}, nil
}

func (r Repository) Helper(foo interface{ Collection(string) }) {
	foo.Collection("x")
}
`
	require.NoError(t, os.WriteFile(filepath.Join(repoDir, "repository.go"), []byte(validRepoSrc), 0644))

	verifier := NewVerifier()
	require.NoError(t, verifier.VerifyPath(tmpDir))
	assert.Empty(t, verifier.Violations())

	invalidRepoSrc := `package example

import (
	"context"
	"example/internal/ports"
	"github.com/skudra-go/ant"
)

type query interface {
	Where(cond ...any) query
	OrderBy(col any) query
}

func Bad(ctx context.Context, q query) {
	_ = ant.Eq("name", "a")
	_ = q.Where("age > ?", 18).OrderBy("created_at")
	_ = ports.Examples
}
`
	require.NoError(t, os.WriteFile(filepath.Join(repoDir, "repository.go"), []byte(invalidRepoSrc), 0644))

	verifier2 := NewVerifier()
	require.NoError(t, verifier2.VerifyPath(tmpDir))

	var sqlViolations int
	for _, v := range verifier2.Violations() {
		if v.Category == "SQL / ant" {
			sqlViolations++
		}
	}
	assert.Equal(t, 3, sqlViolations)
}
