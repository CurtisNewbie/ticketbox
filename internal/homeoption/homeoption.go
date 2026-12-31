package homeoption

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/CurtisNewbie/ticketbox/internal/paging"
	"github.com/curtisnewbie/miso/errs"
	"github.com/curtisnewbie/miso/middleware/dbquery"
	"github.com/curtisnewbie/miso/miso"
	"github.com/curtisnewbie/miso/util/atom"
	"github.com/curtisnewbie/miso/util/idutil"
	"gorm.io/gorm"
)

const TableHomeOption = "home_option"

const tableTicket = "ticket"

const (
	MaxNameLen = 512

	DefaultSize = paging.DefaultSize
	MaxSize     = paging.MaxSize
)

const (
	MinWorkers        = 1
	MaxWorkers        = 10
	DefaultMaxWorkers = 1
)

const (
	ErrCodeValidationFailed   = "VALIDATION_FAILED"
	ErrCodeHomeOptionNotFound = "HOME_OPTION_NOT_FOUND"
)

type HomeOption struct {
	RecordId     string    `json:"recordId" gorm:"primaryKey;size:27"`
	Name         string    `json:"name" gorm:"not null"`
	NameFolded   string    `json:"-" gorm:"not null;default:''"`
	AbsolutePath string    `json:"absolutePath" gorm:"not null;default:''"`
	ExtraPrompt  string    `json:"extraPrompt" gorm:"not null;default:''"`
	MaxWorkers   int       `json:"maxWorkers" gorm:"not null;default:1"`
	Deleted      bool      `json:"deleted" gorm:"not null;default:0;index:idx_home_option_deleted_created,priority:1"`
	CreatedAt    atom.Time `json:"createdAt" gorm:"autoCreateTime;index:idx_home_option_deleted_created,priority:2"`
	UpdatedAt    atom.Time `json:"updatedAt" gorm:"autoUpdateTime"`
}

func (HomeOption) TableName() string {
	return TableHomeOption
}

type Entry struct {
	RecordId     string    `json:"id"`
	Name         string    `json:"name"`
	AbsolutePath string    `json:"absolutePath"`
	ExtraPrompt  string    `json:"extraPrompt"`
	MaxWorkers   int       `json:"maxWorkers"`
	CreatedAt    atom.Time `json:"createdAt"`
	UpdatedAt    atom.Time `json:"updatedAt"`
}

func AutoMigrate(db *gorm.DB) error {
	if err := db.AutoMigrate(&HomeOption{}); err != nil {
		return errs.Wrapf(err, "failed to migrate home_option table")
	}
	return nil
}

var writeLock sync.Mutex

type CreateParam struct {
	Name         string
	AbsolutePath string
	ExtraPrompt  string
	MaxWorkers   *int
}

func Create(rail miso.Rail, db *gorm.DB, p CreateParam) (Entry, error) {
	name := strings.TrimSpace(p.Name)
	extraPrompt := strings.TrimSpace(p.ExtraPrompt)
	if err := validateName(name); err != nil {
		return Entry{}, err
	}
	absolutePath, err := normalizeAbsolutePath(p.AbsolutePath)
	if err != nil {
		return Entry{}, err
	}
	maxWorkers := DefaultMaxWorkers
	if p.MaxWorkers != nil {
		if err := validateMaxWorkers(*p.MaxWorkers); err != nil {
			return Entry{}, err
		}
		maxWorkers = *p.MaxWorkers
	}

	writeLock.Lock()
	defer writeLock.Unlock()

	conflict, err := activeNameExists(rail, db, name, nil)
	if err != nil {
		return Entry{}, err
	}
	if conflict {
		return Entry{}, validationErr("Home Option %q already exists", name)
	}

	now := atom.Now()
	row := HomeOption{
		RecordId:     idutil.New(),
		Name:         name,
		NameFolded:   foldName(name),
		AbsolutePath: absolutePath,
		ExtraPrompt:  extraPrompt,
		MaxWorkers:   maxWorkers,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if _, err := dbquery.NewQuery(rail, db).Table(TableHomeOption).Create(&row); err != nil {
		return Entry{}, errs.Wrapf(err, "failed to create home option")
	}
	return toEntry(row), nil
}

type UpdateParam struct {
	RecordId     string
	Name         string
	AbsolutePath string
	ExtraPrompt  string
	MaxWorkers   *int
}

func Update(rail miso.Rail, db *gorm.DB, p UpdateParam) (Entry, error) {
	name := strings.TrimSpace(p.Name)
	extraPrompt := strings.TrimSpace(p.ExtraPrompt)
	if err := validateName(name); err != nil {
		return Entry{}, err
	}
	absolutePath, err := normalizeAbsolutePath(p.AbsolutePath)
	if err != nil {
		return Entry{}, err
	}
	if p.MaxWorkers != nil {
		if err := validateMaxWorkers(*p.MaxWorkers); err != nil {
			return Entry{}, err
		}
	}

	writeLock.Lock()
	defer writeLock.Unlock()

	row, err := load(rail, db, p.RecordId, true)
	if err != nil {
		return Entry{}, err
	}
	conflict, err := activeNameExists(rail, db, name, &p.RecordId)
	if err != nil {
		return Entry{}, err
	}
	if conflict {
		return Entry{}, validationErr("Home Option %q already exists", name)
	}

	now := atom.Now()
	folded := foldName(name)
	update := dbquery.NewQuery(rail, db).
		Table(TableHomeOption).
		Eq("record_id", p.RecordId).
		Set("name", name).
		Set("name_folded", folded).
		Set("absolute_path", absolutePath).
		Set("extra_prompt", extraPrompt).
		Set("updated_at", now)
	if p.MaxWorkers != nil {
		update = update.Set("max_workers", *p.MaxWorkers)
	}
	if err := update.UpdateAny(); err != nil {
		return Entry{}, errs.Wrapf(err, "failed to update home option %s", p.RecordId)
	}
	row.Name = name
	row.NameFolded = folded
	row.AbsolutePath = absolutePath
	row.ExtraPrompt = extraPrompt
	if p.MaxWorkers != nil {
		row.MaxWorkers = *p.MaxWorkers
	}
	row.UpdatedAt = now
	return toEntry(row), nil
}

func Delete(rail miso.Rail, db *gorm.DB, recordId string) (Entry, error) {
	writeLock.Lock()
	defer writeLock.Unlock()

	row, err := load(rail, db, recordId, false)
	if err != nil {
		return Entry{}, err
	}
	if row.Deleted {
		return toEntry(row), nil
	}
	now := atom.Now()
	if err := dbquery.NewQuery(rail, db).
		Table(TableHomeOption).
		Eq("record_id", recordId).
		Set("deleted", true).
		Set("updated_at", now).
		UpdateAny(); err != nil {
		return Entry{}, errs.Wrapf(err, "failed to delete home option %s", recordId)
	}
	row.Deleted = true
	row.UpdatedAt = now
	return toEntry(row), nil
}

func load(rail miso.Rail, db *gorm.DB, recordId string, activeOnly bool) (HomeOption, error) {
	var row HomeOption
	q := dbquery.NewQuery(rail, db).
		Table(TableHomeOption).
		Eq("record_id", recordId)
	if activeOnly {
		q = q.Eq("deleted", false)
	}
	n, err := q.Scan(&row)
	if err != nil {
		return HomeOption{}, errs.Wrapf(err, "failed to load home option %s", recordId)
	}
	if n < 1 {
		return HomeOption{}, errs.NewErrfCode(ErrCodeHomeOptionNotFound, "Home Option %s not found", recordId)
	}
	return row, nil
}

func FindActiveByName(rail miso.Rail, db *gorm.DB, name string) (HomeOption, bool, error) {
	var row HomeOption
	found, err := dbquery.NewQuery(rail, db).
		Table(TableHomeOption).
		Eq("deleted", false).
		Eq("name_folded", foldName(strings.TrimSpace(name))).
		Limit(1).
		ScanAny(&row)
	if err != nil {
		return HomeOption{}, false, errs.Wrapf(err, "failed to find Home Option by name")
	}
	if !found {
		return HomeOption{}, false, nil
	}
	return row, true, nil
}

func FindActiveByExactName(rail miso.Rail, db *gorm.DB, name string) (HomeOption, bool, error) {
	exact := strings.TrimSpace(name)
	if exact == "" {
		return HomeOption{}, false, nil
	}
	row, found, err := FindActiveByName(rail, db, exact)
	if err != nil {
		return HomeOption{}, false, err
	}
	if !found || row.Name != exact {
		return HomeOption{}, false, nil
	}
	return row, true, nil
}

func FindActiveByAbsolutePath(rail miso.Rail, db *gorm.DB, absolutePath string) (HomeOption, bool, error) {
	target := cleanAbsolutePath(absolutePath)
	if target == "" {
		return HomeOption{}, false, nil
	}
	rows := make([]HomeOption, 0)
	if _, err := dbquery.NewQuery(rail, db).
		Table(TableHomeOption).
		Eq("deleted", false).
		Order("created_at").
		Order("record_id").
		Scan(&rows); err != nil {
		return HomeOption{}, false, errs.Wrapf(err, "failed to find Home Option by absolute path")
	}
	for _, row := range rows {
		if cleanAbsolutePath(row.AbsolutePath) == target {
			return row, true, nil
		}
	}
	return HomeOption{}, false, nil
}

func normalizeAbsolutePath(raw string) (string, error) {
	path := strings.TrimSpace(raw)
	if path == "" {
		return "", validationErr("Absolute Path is required")
	}
	for _, segment := range strings.Split(path, string(filepath.Separator)) {
		if segment == ".." {
			return "", validationErr("Absolute Path must not contain '..' segments")
		}
		if strings.HasPrefix(segment, "-") {
			return "", validationErr("Absolute Path segments must not start with '-'")
		}
	}
	if strings.HasPrefix(path, "~") {
		if path != "~" && !strings.HasPrefix(path, "~/") {
			return "", validationErr("Absolute Path must be absolute or start with ~/")
		}
		home, err := os.UserHomeDir()
		if err != nil || home == "" {
			return "", validationErr("Absolute Path cannot resolve the home directory")
		}
		path = filepath.Join(home, strings.TrimPrefix(path, "~"))
	}
	if !filepath.IsAbs(path) {
		return "", validationErr("Absolute Path must be absolute")
	}
	return filepath.Clean(path), nil
}

func cleanAbsolutePath(path string) string {
	path = strings.TrimSpace(path)
	if path == "" {
		return ""
	}
	return filepath.Clean(path)
}

func activeNameExists(rail miso.Rail, db *gorm.DB, name string, excludeId *string) (bool, error) {
	q := dbquery.NewQuery(rail, db).
		Table(TableHomeOption).
		Eq("deleted", false).
		Eq("name_folded", foldName(name))
	if excludeId != nil {
		q = q.Where("record_id <> ?", *excludeId)
	}
	var row HomeOption
	exists, err := q.Limit(1).ScanAny(&row)
	if err != nil {
		return false, errs.Wrapf(err, "failed to check Home Option name")
	}
	return exists, nil
}

type ListParam struct {
	Page    int
	Size    int
	Keyword string
}

type ListResult struct {
	Page        int
	Size        int
	Total       int64
	HomeOptions []Entry
}

func List(rail miso.Rail, db *gorm.DB, p ListParam) (ListResult, error) {
	page, size, err := paging.Normalize(p.Page, p.Size)
	if err != nil {
		return ListResult{}, err
	}
	p.Page = page
	p.Size = size
	keyword := foldName(strings.TrimSpace(p.Keyword))

	applyFilters := func(q *dbquery.Query) *dbquery.Query {
		q = q.Table(TableHomeOption).Eq("deleted", false)
		if keyword != "" {
			q = q.Where("instr(name_folded, ?) > 0", keyword)
		}
		return q
	}

	total, err := applyFilters(dbquery.NewQuery(rail, db)).Count()
	if err != nil {
		return ListResult{}, errs.Wrapf(err, "failed to count home options")
	}

	rows := make([]HomeOption, 0)
	if _, err := applyFilters(dbquery.NewQuery(rail, db)).Scan(&rows); err != nil {
		return ListResult{}, errs.Wrapf(err, "failed to list home options")
	}

	type ticketHomeCount struct {
		Home  string `gorm:"column:home"`
		Count int64  `gorm:"column:c"`
	}
	ticketCounts := make([]ticketHomeCount, 0)
	if _, err := dbquery.NewQuery(rail, db).
		Table(tableTicket).
		Select("home, COUNT(*) AS c").
		Eq("deleted", false).
		Group("home").
		Scan(&ticketCounts); err != nil {
		return ListResult{}, errs.Wrapf(err, "failed to count tickets by home")
	}
	counts := make(map[string]int64, len(ticketCounts))
	for _, row := range ticketCounts {
		counts[foldName(strings.TrimSpace(row.Home))] += row.Count
	}

	type rankedHomeOption struct {
		row   HomeOption
		count int64
	}
	ranked := make([]rankedHomeOption, len(rows))
	for i, row := range rows {
		ranked[i] = rankedHomeOption{row: row, count: counts[foldName(strings.TrimSpace(row.Name))]}
	}
	sort.Slice(ranked, func(i, j int) bool {
		if ranked[i].count != ranked[j].count {
			return ranked[i].count > ranked[j].count
		}
		if cmp := ranked[i].row.UpdatedAt.Compare(ranked[j].row.UpdatedAt); cmp != 0 {
			return cmp > 0
		}
		return ranked[i].row.RecordId > ranked[j].row.RecordId
	})

	entries := make([]Entry, 0, p.Size)
	offset := (p.Page - 1) * p.Size
	if offset < len(ranked) {
		end := offset + p.Size
		if end > len(ranked) {
			end = len(ranked)
		}
		for _, item := range ranked[offset:end] {
			entries = append(entries, toEntry(item.row))
		}
	}
	return ListResult{Page: p.Page, Size: p.Size, Total: total, HomeOptions: entries}, nil
}

func toEntry(row HomeOption) Entry {
	return Entry{
		RecordId:     row.RecordId,
		Name:         row.Name,
		AbsolutePath: row.AbsolutePath,
		ExtraPrompt:  row.ExtraPrompt,
		MaxWorkers:   row.MaxWorkers,
		CreatedAt:    row.CreatedAt,
		UpdatedAt:    row.UpdatedAt,
	}
}

func foldName(name string) string {
	return strings.ToLower(name)
}

func validateName(name string) error {
	if name == "" {
		return validationErr("Name is required")
	}
	if utf8.RuneCountInString(name) > MaxNameLen {
		return validationErr("Name must be at most %d characters", MaxNameLen)
	}
	return nil
}

func validateMaxWorkers(value int) error {
	if value < MinWorkers || value > MaxWorkers {
		return validationErr("Max Workers must be between %d and %d", MinWorkers, MaxWorkers)
	}
	return nil
}

func validationErr(msg string, args ...any) error {
	return errs.NewErrfCode(ErrCodeValidationFailed, msg, args...)
}
