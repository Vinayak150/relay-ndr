// Package voice sends a single approved test notification. No automatic retry
// is allowed after a possibly committed call. The provider must be configured.
package voice

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

var e164 = regexp.MustCompile(`^\+[1-9][0-9]{7,14}$`)
var account = regexp.MustCompile(`^AC[0-9a-fA-F]{32}$`)
var callID = regexp.MustCompile(`^CA[0-9a-fA-F]{32}$`)

type Client struct {
	Account, Token, From, VerifiedTestNumber string
	endpoint                                 string
	http                                     *http.Client
}

func New(sid, token, from, to string) *Client {
	return &Client{Account: sid, Token: token, From: from, VerifiedTestNumber: to, endpoint: "https://api.twilio.com", http: &http.Client{Timeout: 10 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}

type response struct {
	XMLName xml.Name `xml:"Response"`
	Say     say      `xml:"Say"`
}
type say struct {
	Language string `xml:"language,attr"`
	Text     string `xml:",chardata"`
}

func prompt(lang string) say {
	speech := say{"en-IN", "This is a delivery recovery test. Please open the delivery chat or contact support to choose another delivery option. No shipment change has been made."}
	switch lang {
	case "hi", "hinglish":
		speech = say{"hi-IN", "यह डिलीवरी सहायता का परीक्षण है। नया समय चुनने के लिए डिलीवरी चैट खोलें या सहायता टीम से संपर्क करें। पार्सल में कोई बदलाव नहीं किया गया है।"}
	case "ta":
		speech = say{"ta-IN", "இது டெலிவரி உதவி சோதனை. புதிய நேரத்தைத் தேர்வு செய்ய டெலிவரி உரையாடலைத் திறக்கவும் அல்லது உதவிக் குழுவை அணுகவும். பார்சலில் மாற்றம் செய்யப்படவில்லை."}
	}
	return speech
}

// Preview uses the same fixed, anonymous copy as the provider.
func Preview(lang string) string { return prompt(lang).Text }

func script(lang string) string {
	b, _ := xml.Marshal(response{Say: prompt(lang)})
	return string(b)
}
func (c *Client) Configured() bool {
	return account.MatchString(c.Account) && c.Token != "" && e164.MatchString(c.From) && e164.MatchString(c.VerifiedTestNumber)
}
func (c *Client) PlaceTest(ctx context.Context, lang string) (string, error) {
	if !account.MatchString(c.Account) || c.Token == "" || !e164.MatchString(c.From) || !e164.MatchString(c.VerifiedTestNumber) {
		return "", errors.New("invalid voice configuration")
	}
	form := url.Values{"To": {c.VerifiedTestNumber}, "From": {c.From}, "Twiml": {script(lang)}}
	req, e := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint+"/2010-04-01/Accounts/"+c.Account+"/Calls.json", strings.NewReader(form.Encode()))
	if e != nil {
		return "", errors.New("invalid voice request")
	}
	req.GetBody = nil
	req.SetBasicAuth(c.Account, c.Token)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, e := c.http.Do(req)
	if e != nil {
		return "", errors.New("call outcome uncertain")
	}
	defer res.Body.Close()
	if res.StatusCode != 201 && res.StatusCode != 200 {
		return "", errors.New("call not verified")
	}
	var out struct{ SID string }
	b, e := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if e != nil || json.Unmarshal(b, &out) != nil || !callID.MatchString(out.SID) {
		return "", errors.New("call outcome uncertain")
	}
	return out.SID, nil
}

// CallStatus reads one receipt. Never follow a redirect, retry a write or
// mistake call completion for proof that a particular person heard it.
func (c *Client) CallStatus(ctx context.Context, id string) (string, error) {
	unknown := errors.New("voice status unavailable")
	if !c.Configured() || !callID.MatchString(id) {
		return "", unknown
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.endpoint+"/2010-04-01/Accounts/"+c.Account+"/Calls/"+id+".json", nil)
	if err != nil {
		return "", unknown
	}
	req.SetBasicAuth(c.Account, c.Token)
	res, err := c.http.Do(req)
	if err != nil {
		return "", unknown
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", unknown
	}
	var receipt struct {
		SID              string
		Account          string `json:"account_sid"`
		Status, From, To string
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, 65537))
	if err != nil || len(b) > 65536 || json.Unmarshal(b, &receipt) != nil || receipt.SID != id || receipt.Account != c.Account || receipt.To != c.VerifiedTestNumber || receipt.From != c.From {
		return "", unknown
	}
	switch receipt.Status {
	case "queued", "ringing", "in-progress", "completed", "busy", "failed", "no-answer", "canceled":
		return receipt.Status, nil
	}
	return "", unknown
}
