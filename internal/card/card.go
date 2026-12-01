package card

import (
	"log"
	"strings"

	"github.com/nicola-strappazzon/password-manager/internal/config"
	"github.com/nicola-strappazzon/password-manager/internal/file"
	"github.com/nicola-strappazzon/password-manager/internal/openpgp"

	"github.com/goccy/go-yaml"
)

// Database holds the connection details for the item's database.
type Database struct {
	Engine string `yaml:"engine"`
	Schema string `yaml:"schema"`
}

// UnmarshalYAML keeps backward compatibility with cards created before
// "database" became a mapping: a plain scalar (e.g. "database: postgres") is
// loaded as the engine so old items keep working and are rewritten to the new
// mapping format on the next save.
func (d *Database) UnmarshalYAML(data []byte) error {
	type alias Database
	var mapping alias

	if err := yaml.Unmarshal(data, &mapping); err == nil {
		*d = Database(mapping)
		return nil
	}

	var scalar string
	if err := yaml.Unmarshal(data, &scalar); err != nil {
		return err
	}

	d.Engine = scalar

	return nil
}

type Card struct {
	Certificate    string   `yaml:"certificate"`
	Database       Database `yaml:"database"`
	Email          string   `yaml:"email"`
	Files          Files    `yaml:"files"`
	Host           string   `yaml:"host"`
	Icon           string   `yaml:"icon"`
	IP             string   `yaml:"ip"`
	MAC            string   `yaml:"mac"`
	MasterPassword string   `yaml:"master_password"`
	Name           string   `yaml:"name"`
	Notes          string   `yaml:"notes"`
	OTP            string   `yaml:"otp"`
	Password       string   `yaml:"password"`
	Path           string
	Phone          string `yaml:"phone"`
	Pin            string `yaml:"pin"`
	Port           string `yaml:"port"`
	PUK            string `yaml:"puk"`
	RecoveryCodes  string `yaml:"recovery_codes"`
	RecoveryKey    string `yaml:"recovery_key"`
	SSID           string `yaml:"ssid"`
	SecretKey      string `yaml:"secret_key"`
	Serial         string `yaml:"serial"`
	Token          string `yaml:"token"`
	URL            string `yaml:"url"`
	Username       string `yaml:"username"`
	AWS            struct {
		Region          string `yaml:"region"`
		AccountId       string `yaml:"account_id"`
		AccessKey       string `yaml:"access_key"`
		SecretAccessKey string `yaml:"secret_access_key"`
	} `yaml:"aws"`
}

func New(in string) (c Card) {
	if err := yaml.Unmarshal([]byte(in), &c); err != nil {
		log.Fatal(err)
	}

	return
}

func (c Card) ToString() string {
	out, err := yaml.Marshal(&c)

	if err != nil {
		log.Fatal(err)
	}

	return string(out)
}

func (c Card) Fields() []string {
	return []string{
		"aws.access_key",
		"aws.account_id",
		"aws.region",
		"aws.secret_access_key",
		"certificate",
		"database.engine",
		"database.schema",
		"email",
		"host",
		"icon",
		"ip",
		"mac",
		"master_password",
		"name",
		"notes",
		"otp",
		"password",
		"phone",
		"pin",
		"port",
		"puk",
		"recovery_codes",
		"recovery_key",
		"secret_key",
		"serial",
		"ssid",
		"token",
		"url",
		"username",
	}
}

func (c Card) GetValue(in string) (out string) {
	switch in {
	case "certificate":
		out = c.Certificate
	case "database.engine":
		out = c.Database.Engine
	case "database.schema":
		out = c.Database.Schema
	case "email":
		out = c.Email
	case "host":
		out = c.Host
	case "icon":
		out = c.Icon
	case "ip":
		out = c.IP
	case "mac":
		out = c.MAC
	case "master_password":
		out = c.MasterPassword
	case "name":
		out = c.Name
	case "notes":
		out = c.Notes
	case "otp":
		out = c.OTP
	case "password":
		out = c.Password
	case "phone":
		out = c.Phone
	case "pin":
		out = c.Pin
	case "port":
		out = c.Port
	case "puk":
		out = c.PUK
	case "recovery_codes":
		out = c.RecoveryCodes
	case "recovery_key":
		out = c.RecoveryKey
	case "secret_key":
		out = c.SecretKey
	case "serial":
		out = c.Serial
	case "ssid":
		out = c.SSID
	case "token":
		out = c.Token
	case "url":
		out = c.URL
	case "username":
		out = c.Username
	case "aws.region":
		out = c.AWS.Region
	case "aws.account_id":
		out = c.AWS.AccountId
	case "aws.access_key":
		out = c.AWS.AccessKey
	case "aws.secret_access_key":
		out = c.AWS.SecretAccessKey
	}

	return out
}

func (c *Card) SetValue(key, value string) {
	switch key {
	case "certificate":
		c.Certificate = value
	case "database.engine":
		c.Database.Engine = value
	case "database.schema":
		c.Database.Schema = value
	case "email":
		c.Email = value
	case "host":
		c.Host = value
	case "icon":
		c.Icon = value
	case "ip":
		c.IP = value
	case "mac":
		c.MAC = value
	case "master_password":
		c.MasterPassword = value
	case "name":
		c.Name = value
	case "notes":
		c.Notes = value
	case "otp":
		c.OTP = value
	case "password":
		c.Password = value
	case "phone":
		c.Phone = value
	case "pin":
		c.Pin = value
	case "port":
		c.Port = value
	case "puk":
		c.PUK = value
	case "recovery_codes":
		c.RecoveryCodes = value
	case "recovery_key":
		c.RecoveryKey = value
	case "secret_key":
		c.SecretKey = value
	case "serial":
		c.Serial = value
	case "ssid":
		c.SSID = value
	case "token":
		c.Token = value
	case "url":
		c.URL = value
	case "username":
		c.Username = value
	case "aws.region":
		c.AWS.Region = value
	case "aws.account_id":
		c.AWS.AccountId = value
	case "aws.access_key":
		c.AWS.AccessKey = value
	case "aws.secret_access_key":
		c.AWS.SecretAccessKey = value
	}
}

// HasOTP reports whether the card has an OTP secret.
func (c Card) HasOTP() bool {
	return strings.TrimSpace(c.OTP) != ""
}

func (c *Card) Save() error {
	content, err := openpgp.Encrypt(c.ToString(), config.GetRecipient())
	file.Save(c.Path, content)

	return err
}
