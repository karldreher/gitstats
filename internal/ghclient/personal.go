package ghclient

import (
	"log"
	"time"
)

// personalQuery uses contributionsCollection to find repos the user committed to,
// then fetches commit history from each repo's default branch for the same window.
// $from/$to are DateTime for contributionsCollection; $since/$until are GitTimestamp
// for history — both types use ISO-8601 but are distinct scalars in GitHub's schema.
const personalQuery = `
query($login: String!, $from: DateTime!, $to: DateTime!, $since: GitTimestamp!, $until: GitTimestamp!) {
  user(login: $login) {
    contributionsCollection(from: $from, to: $to) {
      commitContributionsByRepository(maxRepositories: 100) {
        repository {
          nameWithOwner
          defaultBranchRef {
            target {
              ... on Commit {
                history(since: $since, until: $until, first: 100) {
                  nodes {
                    message
                    author {
                      user { login }
                    }
                  }
                  pageInfo { hasNextPage endCursor }
                }
              }
            }
          }
        }
      }
    }
  }
}`

type personalResult struct {
	User struct {
		ContributionsCollection struct {
			CommitContributionsByRepository []struct {
				Repository struct {
					NameWithOwner    string
					DefaultBranchRef *struct {
						Target struct {
							History struct {
								Nodes []struct {
									Message string
									Author  struct {
										User *struct {
											Login string
										}
									}
								}
								PageInfo struct {
									HasNextPage bool
									EndCursor   string
								}
							}
						}
					}
				}
			}
		}
	}
}

func (c *Client) fetchPersonalCommits(since time.Time) ([]CommitData, error) {
	sinceStr := since.UTC().Format(time.RFC3339)
	untilStr := time.Now().UTC().Format(time.RFC3339)

	var result personalResult
	err := c.query(personalQuery, map[string]any{
		"login": c.user,
		"from":  sinceStr,
		"to":    untilStr,
		"since": sinceStr,
		"until": untilStr,
	}, &result)
	if err != nil {
		return nil, err
	}

	var commits []CommitData
	for _, rc := range result.User.ContributionsCollection.CommitContributionsByRepository {
		repo := rc.Repository.NameWithOwner
		if rc.Repository.DefaultBranchRef == nil {
			continue
		}
		history := rc.Repository.DefaultBranchRef.Target.History
		if history.PageInfo.HasNextPage {
			log.Printf("warn: repo %s has >100 commits in window, some may be missed", repo)
		}
		for _, node := range history.Nodes {
			if node.Author.User == nil || node.Author.User.Login != c.user {
				continue
			}
			commits = append(commits, CommitData{
				Message: node.Message,
				Repo:    repo,
				Author:  c.user,
			})
		}
	}
	return commits, nil
}
