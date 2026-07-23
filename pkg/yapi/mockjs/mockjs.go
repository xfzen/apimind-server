package mockjs

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/brianvoe/gofakeit/v7"
)

var tokenRE = regexp.MustCompile(`@[A-Za-z][A-Za-z0-9_]*(?:\([^)]*\))?`)

type Generator struct {
	faker *gofakeit.Faker
}

func New(seed int64) *Generator {
	if seed < 0 {
		seed = -seed
	}
	return &Generator{faker: gofakeit.New(uint64(seed))}
}

func GenerateToken(token string) (string, error) {
	return New(time.Now().UnixNano()).GenerateToken(token)
}

func MockTemplate(input any, seed int64) (any, error) {
	return New(seed).MockTemplate(input)
}

func (g *Generator) GenerateToken(token string) (string, error) {
	name := normalizeToken(token)
	switch name {
	case "string":
		return g.faker.LetterN(8), nil
	case "natural", "id":
		return strconv.Itoa(g.faker.Number(1, 100000)), nil
	case "integer":
		return strconv.Itoa(g.faker.Number(-100000, 100000)), nil
	case "float":
		return fmt.Sprintf("%.2f", g.faker.Float64Range(1, 100000)), nil
	case "character":
		return g.faker.LetterN(1), nil
	case "boolean":
		return strconv.FormatBool(g.faker.Bool()), nil
	case "url":
		return g.faker.URL(), nil
	case "domain":
		return g.faker.DomainName(), nil
	case "ip":
		return g.faker.IPv4Address(), nil
	case "guid":
		return g.faker.UUID(), nil
	case "now", "datetime":
		return g.faker.Date().Format("2006-01-02 15:04:05"), nil
	case "timestamp":
		return strconv.FormatInt(g.faker.Date().Unix(), 10), nil
	case "date":
		return g.faker.Date().Format("2006-01-02"), nil
	case "time":
		return g.faker.Date().Format("15:04:05"), nil
	case "image":
		return "https://dummyimage.com/120x80", nil
	case "imagedata":
		return "data:image/png;base64,iVBORw0KGgo=", nil
	case "color":
		return g.faker.Color(), nil
	case "hex":
		return g.faker.HexColor(), nil
	case "rgba":
		rgb := g.faker.RGBColor()
		return fmt.Sprintf("rgba(%d,%d,%d,0.5)", rgb[0], rgb[1], rgb[2]), nil
	case "rgb":
		rgb := g.faker.RGBColor()
		return fmt.Sprintf("rgb(%d,%d,%d)", rgb[0], rgb[1], rgb[2]), nil
	case "hsl":
		return fmt.Sprintf("hsl(%d,%d%%,%d%%)", g.faker.Number(0, 359), g.faker.Number(0, 100), g.faker.Number(0, 100)), nil
	case "email":
		return g.faker.Email(), nil
	case "paragraph", "cparagraph":
		return strings.Join([]string{g.faker.Sentence(8), g.faker.Sentence(8)}, " "), nil
	case "sentence", "csentence":
		return g.faker.Sentence(8), nil
	case "word", "cword":
		return g.faker.Word(), nil
	case "title", "ctitle":
		return g.faker.Sentence(4), nil
	case "name", "cname":
		return g.faker.Name(), nil
	case "first", "cfirst":
		return g.faker.FirstName(), nil
	case "last", "clast":
		return g.faker.LastName(), nil
	case "region", "province":
		return g.faker.State(), nil
	case "city":
		return g.faker.City(), nil
	case "county":
		return g.faker.Country(), nil
	case "upper":
		return strings.ToUpper(g.faker.LetterN(6)), nil
	case "lower":
		return strings.ToLower(g.faker.LetterN(6)), nil
	case "pick":
		return "one", nil
	case "shuffle":
		return "one,two,three", nil
	case "protocol":
		if g.faker.Bool() {
			return "http", nil
		}
		return "https", nil
	default:
		return "", fmt.Errorf("mockjs: unsupported token %q", token)
	}
}

func (g *Generator) MockTemplate(input any) (any, error) {
	return g.mockValue(input, map[string]int{})
}

func (g *Generator) mockValue(input any, counters map[string]int) (any, error) {
	switch v := input.(type) {
	case map[string]any:
		out := make(map[string]any, len(v))
		for key, val := range v {
			name, rule := splitRule(key)
			if rule.repeat > 0 {
				arr, ok := val.([]any)
				if ok {
					items := make([]any, 0, rule.repeat)
					for i := 0; i < rule.repeat; i++ {
						if len(arr) == 0 {
							break
						}
						item, err := g.mockValue(arr[0], counters)
						if err != nil {
							return nil, err
						}
						items = append(items, item)
					}
					out[name] = items
					continue
				}
			}
			if rule.increment {
				base := numberToInt(val)
				next := counters[name]
				if next == 0 {
					next = base
				} else {
					next++
				}
				counters[name] = next
				out[name] = next
				continue
			}
			mocked, err := g.mockValue(val, counters)
			if err != nil {
				return nil, err
			}
			out[name] = mocked
		}
		return out, nil
	case []any:
		out := make([]any, 0, len(v))
		for _, item := range v {
			mocked, err := g.mockValue(item, counters)
			if err != nil {
				return nil, err
			}
			out = append(out, mocked)
		}
		return out, nil
	case string:
		return g.mockString(v)
	default:
		return input, nil
	}
}

func (g *Generator) mockString(s string) (string, error) {
	var firstErr error
	out := tokenRE.ReplaceAllStringFunc(s, func(token string) string {
		if firstErr != nil {
			return token
		}
		val, err := g.GenerateToken(token)
		if err != nil {
			firstErr = err
			return token
		}
		return val
	})
	return out, firstErr
}

type rule struct {
	repeat    int
	increment bool
}

func splitRule(key string) (string, rule) {
	name, raw, ok := strings.Cut(key, "|")
	if !ok {
		return key, rule{}
	}
	if strings.HasPrefix(raw, "+") {
		return name, rule{increment: true}
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n <= 0 {
		return name, rule{}
	}
	return name, rule{repeat: n}
}

func normalizeToken(token string) string {
	token = strings.TrimSpace(token)
	token = strings.TrimPrefix(token, "@")
	if idx := strings.IndexByte(token, '('); idx >= 0 {
		token = token[:idx]
	}
	return strings.ToLower(token)
}

func numberToInt(v any) int {
	switch n := v.(type) {
	case int:
		return n
	case int64:
		return int(n)
	case float64:
		return int(n)
	default:
		return 1
	}
}
