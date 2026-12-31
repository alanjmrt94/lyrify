package version

import "testing"

func TestVersionAndAuthor(t *testing.T) {
	if Version == "" {
		t.Fatal("Version vacía")
	}
	if AuthorName == "" || AuthorEmail == "" {
		t.Fatal("autor incompleto")
	}
	if GitHubURL == "" || LaunchpadURL == "" {
		t.Fatal("URLs vacías")
	}
}
