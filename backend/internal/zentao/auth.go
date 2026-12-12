package zentao

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

var verifyRandPattern = regexp.MustCompile(`verifyRand[^>]*value=['"](\d+)`)

func md5Hex(value string) string {
	sum := md5.Sum([]byte(value))
	return hex.EncodeToString(sum[:])
}

// Validate checks the current session and returns the signed-in user.
func (c *Client) Validate(ctx context.Context) (User, error) {
	data, err := c.Get(ctx, "my-profile.json")
	if err != nil {
		return User{}, err
	}
	var page struct {
		User User `json:"user"`
	}
	if err := json.Unmarshal(data, &page); err != nil {
		return User{}, fmt.Errorf("%w: %v", ErrUpstream, err)
	}
	if page.User.Account == "" {
		return User{}, ErrLoginRequired
	}
	page.User.RealName = flexibleText(htmlText(string(page.User.RealName)))
	return page.User, nil
}

// Login signs in. Cookie mode only validates the imported cookie; password mode
// performs ZenTao's rand + md5(md5(pwd)+rand) form login; sso mode goes through
// the login centre's password-less entry to fetch a fresh zentaosid.
func (c *Client) Login(ctx context.Context) (User, error) {
	if c.cfg.AuthMode == "sso" {
		return c.loginViaSSO(ctx)
	}
	if c.cfg.AuthMode != "password" {
		return c.Validate(ctx)
	}
	if c.cfg.Username == "" || c.cfg.Password == "" {
		return User{}, fmt.Errorf("%w: username and password are required", ErrInvalidParam)
	}
	randValue, err := c.fetchRand(ctx)
	if err != nil {
		return User{}, err
	}
	form := url.Values{}
	form.Set("account", c.cfg.Username)
	form.Set("password", md5Hex(md5Hex(c.cfg.Password)+randValue))
	form.Set("keepLogin", "on")
	form.Set("referer", c.Base()+"/")
	body, err := c.postFormRaw(ctx, "user-login.json", form)
	if err != nil {
		return User{}, err
	}
	if strings.Contains(string(body), "user-login") {
		return User{}, ErrLoginRequired
	}
	return c.Validate(ctx)
}

func (c *Client) fetchRand(ctx context.Context) (string, error) {
	if data, err := c.Get(ctx, "user-login.json"); err == nil {
		var page struct {
			Rand json.RawMessage `json:"rand"`
		}
		if json.Unmarshal(data, &page) == nil && len(page.Rand) > 0 {
			var text string
			if json.Unmarshal(page.Rand, &text) == nil && text != "" {
				return text, nil
			}
			var number json.Number
			if json.Unmarshal(page.Rand, &number) == nil {
				return number.String(), nil
			}
		}
	}
	body, err := c.getRaw(ctx, "user-login.html")
	if err != nil {
		return "", err
	}
	match := verifyRandPattern.FindSubmatch(body)
	if len(match) < 2 {
		return "", fmt.Errorf("%w: login page has no verifyRand", ErrUpstream)
	}
	return string(match[1]), nil
}
