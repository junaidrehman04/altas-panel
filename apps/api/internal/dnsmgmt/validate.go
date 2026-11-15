package dnsmgmt

import (
	"errors"
	"fmt"
	"net"
	"net/mail"
	"strconv"
	"strings"
	"unicode"
)

var (
	ErrValidation = errors.New("dns validation failed")
	ErrNotFound   = errors.New("not found")
	ErrConflict   = errors.New("conflict")
)

var allowedTypes = map[string]struct{}{
	"A": {}, "AAAA": {}, "CNAME": {}, "MX": {}, "TXT": {}, "NS": {}, "SRV": {}, "CAA": {},
}

func validateFQDN(name string, allowAbsolute bool) (string, error) {
	name = strings.TrimSpace(strings.ToLower(name))
	if name == "" {
		return "", fmt.Errorf("%w: empty name", ErrValidation)
	}
	if strings.ContainsAny(name, " \t\r\n\x00;()\"'\\") {
		return "", fmt.Errorf("%w: invalid characters in name", ErrValidation)
	}
	if strings.HasPrefix(name, ".") || strings.Contains(name, "..") {
		return "", fmt.Errorf("%w: invalid name", ErrValidation)
	}
	trimmed := strings.TrimSuffix(name, ".")
	if trimmed == "" || len(trimmed) > 253 {
		return "", fmt.Errorf("%w: name length", ErrValidation)
	}
	labels := strings.Split(trimmed, ".")
	if len(labels) < 2 && allowAbsolute {
		// single-label hostnames are refused for apex domains
		return "", fmt.Errorf("%w: domain needs at least two labels", ErrValidation)
	}
	for _, label := range labels {
		if label == "" || len(label) > 63 {
			return "", fmt.Errorf("%w: bad label", ErrValidation)
		}
		if label[0] == '-' || label[len(label)-1] == '-' {
			return "", fmt.Errorf("%w: bad label edges", ErrValidation)
		}
		for _, r := range label {
			if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' {
				continue
			}
			return "", fmt.Errorf("%w: bad label character", ErrValidation)
		}
	}
	return trimmed, nil
}

func validateRelativeName(name string) (string, error) {
	name = strings.TrimSpace(strings.ToLower(name))
	if name == "" || name == "@" {
		return "@", nil
	}
	if strings.ContainsAny(name, " \t\r\n\x00;()\"'\\") || strings.Contains(name, "..") {
		return "", fmt.Errorf("%w: invalid record name", ErrValidation)
	}
	name = strings.TrimSuffix(name, ".")
	if name == "" || len(name) > 253 {
		return "", fmt.Errorf("%w: record name length", ErrValidation)
	}
	for _, label := range strings.Split(name, ".") {
		if label == "*" {
			continue
		}
		if label == "" || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return "", fmt.Errorf("%w: bad record label", ErrValidation)
		}
		for _, r := range label {
			if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' {
				continue
			}
			return "", fmt.Errorf("%w: bad record character", ErrValidation)
		}
	}
	return name, nil
}

func validateRecordType(t string) (string, error) {
	t = strings.ToUpper(strings.TrimSpace(t))
	if _, ok := allowedTypes[t]; !ok {
		return "", fmt.Errorf("%w: unsupported type %q", ErrValidation, t)
	}
	return t, nil
}

func validateTTL(ttl int) (int, error) {
	if ttl <= 0 {
		return 300, nil
	}
	if ttl < 60 || ttl > 86400*7 {
		return 0, fmt.Errorf("%w: ttl out of range", ErrValidation)
	}
	return ttl, nil
}

func validateContent(typ, content string, priority int) (string, int, error) {
	content = strings.TrimSpace(content)
	if content == "" || len(content) > 1024 {
		return "", 0, fmt.Errorf("%w: empty or oversized content", ErrValidation)
	}
	if strings.ContainsAny(content, "\r\n\x00") {
		return "", 0, fmt.Errorf("%w: content has control characters", ErrValidation)
	}
	switch typ {
	case "A":
		ip := net.ParseIP(content)
		if ip == nil || ip.To4() == nil {
			return "", 0, fmt.Errorf("%w: A requires IPv4", ErrValidation)
		}
		return ip.To4().String(), 0, nil
	case "AAAA":
		ip := net.ParseIP(content)
		if ip == nil || ip.To4() != nil {
			return "", 0, fmt.Errorf("%w: AAAA requires IPv6", ErrValidation)
		}
		return ip.String(), 0, nil
	case "CNAME", "NS":
		fqdn, err := validateFQDN(content, true)
		if err != nil {
			return "", 0, err
		}
		return fqdn + ".", 0, nil
	case "MX":
		if priority < 0 || priority > 65535 {
			return "", 0, fmt.Errorf("%w: MX priority", ErrValidation)
		}
		fqdn, err := validateFQDN(content, true)
		if err != nil {
			return "", 0, err
		}
		return fqdn + ".", priority, nil
	case "TXT":
		if len(content) > 512 {
			return "", 0, fmt.Errorf("%w: TXT too long", ErrValidation)
		}
		return content, 0, nil
	case "SRV":
		// content: weight port target  (priority separate)
		if priority < 0 || priority > 65535 {
			return "", 0, fmt.Errorf("%w: SRV priority", ErrValidation)
		}
		parts := strings.Fields(content)
		if len(parts) != 3 {
			return "", 0, fmt.Errorf("%w: SRV content must be weight port target", ErrValidation)
		}
		weight, err1 := strconv.Atoi(parts[0])
		port, err2 := strconv.Atoi(parts[1])
		if err1 != nil || err2 != nil || weight < 0 || weight > 65535 || port < 0 || port > 65535 {
			return "", 0, fmt.Errorf("%w: SRV weight/port", ErrValidation)
		}
		target, err := validateFQDN(parts[2], true)
		if err != nil {
			return "", 0, err
		}
		return fmt.Sprintf("%d %d %s.", weight, port, target), priority, nil
	case "CAA":
		parts := strings.Fields(content)
		if len(parts) < 3 {
			return "", 0, fmt.Errorf("%w: CAA content must be flags tag value", ErrValidation)
		}
		flags, err := strconv.Atoi(parts[0])
		if err != nil || flags < 0 || flags > 255 {
			return "", 0, fmt.Errorf("%w: CAA flags", ErrValidation)
		}
		tag := parts[1]
		if tag != "issue" && tag != "issuewild" && tag != "iodef" {
			return "", 0, fmt.Errorf("%w: CAA tag", ErrValidation)
		}
		value := strings.Join(parts[2:], " ")
		value = strings.Trim(value, `"`)
		if value == "" || strings.ContainsAny(value, "\"\r\n") {
			return "", 0, fmt.Errorf("%w: CAA value", ErrValidation)
		}
		return fmt.Sprintf("%d %s %q", flags, tag, value), 0, nil
	default:
		return "", 0, fmt.Errorf("%w: type", ErrValidation)
	}
}

func validateOptionalIP(kind, value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", nil
	}
	ip := net.ParseIP(value)
	if ip == nil {
		return "", fmt.Errorf("%w: invalid %s", ErrValidation, kind)
	}
	if kind == "ipv4" {
		if ip.To4() == nil {
			return "", fmt.Errorf("%w: expected IPv4", ErrValidation)
		}
		return ip.To4().String(), nil
	}
	if ip.To4() != nil {
		return "", fmt.Errorf("%w: expected IPv6", ErrValidation)
	}
	return ip.String(), nil
}

func validateSOAMbox(mbox string) (string, error) {
	mbox = strings.TrimSpace(strings.ToLower(mbox))
	if mbox == "" {
		return "hostmaster", nil
	}
	if strings.Contains(mbox, "@") {
		addr, err := mail.ParseAddress(mbox)
		if err != nil {
			return "", fmt.Errorf("%w: soa mbox email", ErrValidation)
		}
		parts := strings.SplitN(addr.Address, "@", 2)
		if len(parts) != 2 {
			return "", fmt.Errorf("%w: soa mbox", ErrValidation)
		}
		local := strings.ReplaceAll(parts[0], ".", "\\.")
		host, err := validateFQDN(parts[1], true)
		if err != nil {
			return "", err
		}
		return local + "." + host, nil
	}
	// already in DNS form hostmaster.example.com
	fqdn, err := validateFQDN(mbox, true)
	if err != nil {
		return "", err
	}
	return fqdn, nil
}

func normalizeStatus(status string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "", "active":
		return "active", nil
	case "disabled":
		return "disabled", nil
	default:
		return "", fmt.Errorf("%w: status", ErrValidation)
	}
}
