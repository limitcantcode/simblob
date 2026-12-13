package main

import (
	"encoding/hex"
	"flag"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
	"time"

	blobdb "github.com/limitcantcode/simblob/db"
)

func main() {
	log.SetFlags(0)
	if err := run(os.Args[1:]); err != nil {
		log.Fatal(err)
	}
}

func run(args []string) error {
	profile, rest, err := splitGlobal(args)
	if err != nil {
		fmt.Fprint(os.Stderr, usageText)
		return err
	}
	if len(rest) == 0 {
		fmt.Fprint(os.Stderr, usageText)
		return fmt.Errorf("missing subcommand")
	}
	switch rest[0] {
	case "help", "-h", "--help":
		fmt.Fprint(os.Stdout, usageText)
		return nil
	case "upload", "delete", "download", "search", "cleanup", "promote":
	default:
		fmt.Fprint(os.Stderr, usageText)
		return fmt.Errorf("unknown subcommand %q", rest[0])
	}

	cfg, cfgPath, err := LoadConfig(profile)
	if err != nil {
		return err
	}
	log.Printf("Using profile %s", cfgPath)
	log.Printf("Store %s", cfg.FSRoot)
	log.Printf("Database %s", cfg.DBPath)

	switch rest[0] {
	case "upload":
		return cmdUpload(rest[1:], cfg)
	case "delete":
		return cmdDelete(rest[1:], cfg)
	case "download":
		return cmdDownload(rest[1:], cfg)
	case "search":
		return cmdSearch(rest[1:], cfg)
	case "cleanup":
		return cmdCleanup(rest[1:], cfg)
	default:
		return cmdPromote(rest[1:], cfg)
	}
}

func splitGlobal(args []string) (profile string, rest []string, err error) {
	for len(args) > 0 {
		switch {
		case args[0] == "--":
			return profile, args[1:], nil
		case args[0] == "--profile":
			if len(args) < 2 {
				return "", nil, fmt.Errorf("--profile requires a value")
			}
			profile = args[1]
			args = args[2:]
		case strings.HasPrefix(args[0], "--profile="):
			profile = strings.TrimPrefix(args[0], "--profile=")
			if profile == "" {
				return "", nil, fmt.Errorf("--profile requires a value")
			}
			args = args[1:]
		case strings.HasPrefix(args[0], "-"):
			return "", nil, fmt.Errorf("unknown option %q before the subcommand", args[0])
		default:
			return profile, args, nil
		}
	}
	return profile, nil, nil
}

const usageText = `simblob [--profile name|path] <command> [options]

A tool for managing a blobs via a filesystem and database. NOT DESIGNED FOR CONCURRENT OPERATIONS!

Profiles are JSON files with "fsRoot", "dbPath", and "defaultExpiryOffset" (seconds; default 604800, 7 days).
Paths may be absolute, relative, or start with ~/.
A bare name loads $XDG_CONFIG_HOME/simblob/<name>.json, or ~/.config/simblob/<name>.json when XDG_CONFIG_HOME is unset.
The default profile is default.json in that directory, created on first run.

Commands:
  upload     --target path --name label [--force] [--no-expire]
  delete     [filters] [--hard] [--wipe-all] [--force]
  download   [filters] [--dest path] [--unpack] [--all] [--force]
  search     [filters]
  cleanup    [--deactivate-expired] [--remove-untracked] [--remove-orphans] [--hard-delete-inactive] [--force]
  promote    [filters] [--force]

Filters (delete, download, search, promote):
  --hash hex          repeatable
  --name string       repeatable
  --min-size n        --max-size n
  --min-created t     --max-created t
  --min-accessed t    --max-accessed t
  --min-expiry t      --max-expiry t
  --active true|false
Timestamps are unix seconds or RFC3339.
`

type multiString []string

func (m *multiString) String() string { return strings.Join(*m, ",") }
func (m *multiString) Set(v string) error {
	*m = append(*m, v)
	return nil
}

type filterFlags struct {
	hashes      multiString
	names       multiString
	minSize     string
	maxSize     string
	minCreated  string
	maxCreated  string
	minAccessed string
	maxAccessed string
	minExpiry   string
	maxExpiry   string
	active      string
}

func addFilterFlags(fs *flag.FlagSet) *filterFlags {
	f := &filterFlags{}
	fs.Var(&f.hashes, "hash", "blob hash in hex (repeatable)")
	fs.Var(&f.names, "name", "blob name (repeatable)")
	fs.StringVar(&f.minSize, "min-size", "", "minimum size in MB")
	fs.StringVar(&f.maxSize, "max-size", "", "maximum size in MB")
	fs.StringVar(&f.minCreated, "min-created", "", "minimum created time")
	fs.StringVar(&f.maxCreated, "max-created", "", "maximum created time")
	fs.StringVar(&f.minAccessed, "min-accessed", "", "minimum last-accessed time")
	fs.StringVar(&f.maxAccessed, "max-accessed", "", "maximum last-accessed time")
	fs.StringVar(&f.minExpiry, "min-expiry", "", "minimum expiry time")
	fs.StringVar(&f.maxExpiry, "max-expiry", "", "maximum expiry time")
	fs.StringVar(&f.active, "active", "", "filter by IsActive: true or false")
	return f
}

func (f *filterFlags) toFilter() (blobdb.DbFilter, error) {
	var filter blobdb.DbFilter
	var err error
	if len(f.hashes) > 0 {
		hashes := make([][]byte, 0, len(f.hashes))
		for _, h := range f.hashes {
			raw, err := hex.DecodeString(h)
			if err != nil || len(raw) != 32 {
				return filter, fmt.Errorf("hash %q must be 32 bytes of hex", h)
			}
			hashes = append(hashes, raw)
		}
		filter.Hashes = &hashes
	}
	if len(f.names) > 0 {
		names := append([]string(nil), f.names...)
		filter.Names = &names
	}
	if filter.MinSize, err = optionalUint(f.minSize); err != nil {
		return filter, fmt.Errorf("min-size: %w", err)
	}
	if filter.MaxSize, err = optionalUint(f.maxSize); err != nil {
		return filter, fmt.Errorf("max-size: %w", err)
	}
	if filter.MinCreatedTimestamp, err = optionalTime(f.minCreated); err != nil {
		return filter, fmt.Errorf("min-created: %w", err)
	}
	if filter.MaxCreatedTimestamp, err = optionalTime(f.maxCreated); err != nil {
		return filter, fmt.Errorf("max-created: %w", err)
	}
	if filter.MinLastAccessedTimestamp, err = optionalTime(f.minAccessed); err != nil {
		return filter, fmt.Errorf("min-accessed: %w", err)
	}
	if filter.MaxLastAccessedTimestamp, err = optionalTime(f.maxAccessed); err != nil {
		return filter, fmt.Errorf("max-accessed: %w", err)
	}
	if filter.MinExpiryTimestamp, err = optionalTime(f.minExpiry); err != nil {
		return filter, fmt.Errorf("min-expiry: %w", err)
	}
	if filter.MaxExpiryTimestamp, err = optionalTime(f.maxExpiry); err != nil {
		return filter, fmt.Errorf("max-expiry: %w", err)
	}
	if filter.IsActive, err = optionalBool(f.active); err != nil {
		return filter, fmt.Errorf("active: %w", err)
	}
	return filter, nil
}

func optionalUint(s string) (*uint, error) {
	if s == "" {
		return nil, nil
	}
	n, err := strconv.ParseUint(s, 10, 64)
	if err != nil {
		return nil, err
	}
	v := uint(n)
	return &v, nil
}

func optionalBool(s string) (*bool, error) {
	if s == "" {
		return nil, nil
	}
	b, err := strconv.ParseBool(s)
	if err != nil {
		return nil, err
	}
	return &b, nil
}

func optionalTime(s string) (*uint, error) {
	if s == "" {
		return nil, nil
	}
	if n, err := strconv.ParseUint(s, 10, 64); err == nil {
		v := uint(n)
		return &v, nil
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return nil, fmt.Errorf("%q is not unix seconds or RFC3339", s)
	}
	v := uint(t.UTC().Unix())
	return &v, nil
}

func newCmd(name string) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(os.Stderr)
	return fs
}

func cmdUpload(args []string, cfg Config) error {
	fs := newCmd("upload")
	target := fs.String("target", "", "file or directory to upload")
	name := fs.String("name", "", "name stored with the blob")
	force := fs.Bool("force", false, "overwrite clashing hashes without asking")
	noExpire := fs.Bool("no-expire", false, "store ExpiryTimestamp as 0")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *target == "" || *name == "" {
		return fmt.Errorf("upload requires --target and --name")
	}
	return Upload(*target, *name, *force, *noExpire, cfg.DefaultExpiryOffset, cfg.FSRoot, cfg.DBPath)
}

func cmdDelete(args []string, cfg Config) error {
	fs := newCmd("delete")
	filters := addFilterFlags(fs)
	hard := fs.Bool("hard", false, "remove the DB row and blob directory")
	wipeAll := fs.Bool("wipe-all", false, "with an empty filter, delete the entire database and store")
	force := fs.Bool("force", false, "skip confirmation")
	if err := fs.Parse(args); err != nil {
		return err
	}
	filter, err := filters.toFilter()
	if err != nil {
		return err
	}
	return Delete(filter, *hard, *wipeAll, *force, cfg.FSRoot, cfg.DBPath)
}

func cmdDownload(args []string, cfg Config) error {
	fs := newCmd("download")
	filters := addFilterFlags(fs)
	dest := fs.String("dest", "", "destination directory (default: current directory)")
	unpack := fs.Bool("unpack", false, "copy blob contents into the destination root")
	all := fs.Bool("all", false, "with an empty filter, download every blob")
	force := fs.Bool("force", false, "skip confirmation")
	if err := fs.Parse(args); err != nil {
		return err
	}
	filter, err := filters.toFilter()
	if err != nil {
		return err
	}
	return Download(filter, *dest, *unpack, *all, *force, cfg.FSRoot, cfg.DBPath)
}

func cmdSearch(args []string, cfg Config) error {
	fs := newCmd("search")
	filters := addFilterFlags(fs)
	if err := fs.Parse(args); err != nil {
		return err
	}
	filter, err := filters.toFilter()
	if err != nil {
		return err
	}
	return Search(filter, cfg.DBPath)
}

func cmdCleanup(args []string, cfg Config) error {
	fs := newCmd("cleanup")
	deactivate := fs.Bool("deactivate-expired", false, "set IsActive=false on expired rows before deletion")
	untracked := fs.Bool("remove-untracked", false, "delete blob directories not in the database")
	orphans := fs.Bool("remove-orphans", false, "delete database rows with no blob directory")
	inactive := fs.Bool("hard-delete-inactive", false, "hard-delete rows with IsActive=false")
	force := fs.Bool("force", false, "skip confirmation")
	if err := fs.Parse(args); err != nil {
		return err
	}
	return Cleanup(*deactivate, *untracked, *orphans, *inactive, *force, cfg.FSRoot, cfg.DBPath)
}

func cmdPromote(args []string, cfg Config) error {
	fs := newCmd("promote")
	filters := addFilterFlags(fs)
	force := fs.Bool("force", false, "skip confirmation")
	if err := fs.Parse(args); err != nil {
		return err
	}
	filter, err := filters.toFilter()
	if err != nil {
		return err
	}
	return Promote(filter, *force, cfg.DBPath)
}
