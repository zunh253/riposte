package pull

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// Ref names one pull request on GitHub.
type Ref struct {
	Owner  string
	Repo   string
	Number int
}

// Repository names one repository on GitHub.
type Repository struct {
	Owner string
	Name  string
}

func (r Repository) String() string { return r.Owner + "/" + r.Name }

// Same compares two repositories the way GitHub does, without regard to upper and lower case.
func (r Repository) Same(other Repository) bool { return strings.EqualFold(r.String(), other.String()) }

// ParseRepository reads the form owner/name.
func ParseRepository(text string) (Repository, error) {
	owner, name, found := strings.Cut(text, "/")
	if !found {
		return Repository{}, fmt.Errorf("%q is no repository, such as acme/web-app", text)
	}
	return NewRepository(owner, name)
}

// Repository returns the repository that the pull request belongs to.
func (r Ref) Repository() Repository { return Repository{Owner: r.Owner, Name: r.Repo} }

// Same compares like GitHub, where upper and lower case don't matter.
func (r Ref) Same(other Ref) bool {
	return r.Number == other.Number && r.Repository().Same(other.Repository())
}

// Key is the same for everything that's Same. Use it for maps.
func (r Ref) Key() string { return strings.ToLower(r.String()) }

// Short leaves out the owner: web-app#95.
func (r Ref) Short() string { return fmt.Sprintf("%s#%d", r.Repo, r.Number) }

func (r Ref) String() string { return fmt.Sprintf("%s/%s#%d", r.Owner, r.Repo, r.Number) }

// URL is the pull request's page on GitHub.
func (r Ref) URL() string {
	return fmt.Sprintf("https://github.com/%s/%s/pull/%d", r.Owner, r.Repo, r.Number)
}

// ErrLinearLink says that a Linear link was given where a GitHub link is needed.
var ErrLinearLink = errors.New("this is a Linear link: pass the GitHub link instead, which Linear's get_diff returns as `url`")

// ParseRef reads a GitHub link or the form owner/repo#number.
func ParseRef(text string) (Ref, error) {
	text = strings.TrimSpace(text)
	if strings.Contains(text, "linear.app/") {
		return Ref{}, ErrLinearLink
	}
	// Anchored at both ends: what comes after the number in a link may only be a path, a query or a fragment.
	link := regexp.MustCompile(`^(?:https?://)?(?:www\.)?github\.com/([^/\s]+)/([^/\s]+)/pull/(\d+)(?:[/?#]\S*)?$`)
	short := regexp.MustCompile(`^([^/\s]+)/([^/#\s]+)#(\d+)$`)
	match := link.FindStringSubmatch(text)
	if match == nil {
		match = short.FindStringSubmatch(text)
	}
	if match == nil {
		return Ref{}, fmt.Errorf("%q is no pull request: use its GitHub link or owner/repo#123", text)
	}
	repository, err := NewRepository(match[1], match[2])
	if err != nil {
		return Ref{}, err
	}
	number, err := strconv.Atoi(match[3])
	if err != nil || number < 1 {
		return Ref{}, fmt.Errorf("%q has no valid pull request number", text)
	}
	return Ref{Owner: repository.Owner, Repo: repository.Name, Number: number}, nil
}

// NewRepository checks both names against GitHub's naming rules, because they're passed on to other programs.
func NewRepository(owner, name string) (Repository, error) {
	if !regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,99}$`).MatchString(owner) {
		return Repository{}, fmt.Errorf("%q is no valid GitHub owner", owner)
	}
	if !regexp.MustCompile(`^[A-Za-z0-9._-]{1,100}$`).MatchString(name) || strings.HasPrefix(name, "-") || strings.Trim(name, ".") == "" {
		return Repository{}, fmt.Errorf("%q is no valid GitHub repository name", name)
	}
	return Repository{Owner: owner, Name: name}, nil
}

// ParseRemote finds the repository in a Git remote. The host isn't checked, because it may be an SSH alias.
func ParseRemote(remote string) (Repository, error) {
	match := regexp.MustCompile(`[:/]([^/:\s]+)/([^/\s]+?)(?:\.git)?/?$`).FindStringSubmatch(strings.TrimSpace(remote))
	if match == nil {
		return Repository{}, fmt.Errorf("the remote %q has no owner and repository", remote)
	}
	return NewRepository(match[1], match[2])
}
