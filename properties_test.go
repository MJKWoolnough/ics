package ics

import (
	"errors"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"vimagination.zapto.org/parser"
)

type typeProp struct {
	Value  string
	Params []parser.Token
	Error  error
	Output string
}

func testProps[T any, PT interface {
	*T
	prop
}](t *testing.T, tests []typeProp) {
	for n, test := range tests {
		var section PT = new(T)

		if err := section.decode(test.Params, test.Value); !errors.Is(err, test.Error) {
			if test.Error == nil {
				t.Errorf("test %d: expecting nil error, got %v", n+1, err)
			} else if errv := reflect.New(reflect.TypeOf(test.Error)); !errors.As(err, errv.Interface()) || !reflect.DeepEqual(test.Error, errv.Elem().Interface().(error)) {
				t.Errorf("test %d: expecting error %v, got %v", n+1, test.Error, err)
			}
		}

		if test.Error == nil {
			var buf strings.Builder

			section.encode(&buf)

			if out := buf.String(); out != test.Output {
				t.Errorf("test %d: expecting output %q, got %q", n+1, test.Output, out)
			}
		}
	}
}

func testPropOptions[T any, PT interface {
	*T
	prop
}](t *testing.T, prop string, opts ...string) {
	var tests []typeProp

	for _, opt := range opts {
		for i := range 1 << len(opt) {
			var sb strings.Builder

			for n, c := range opt {
				if c < 'A' || c > 'Z' {
					sb.WriteByte(byte(c))

					continue
				}

				if i&(1<<n) == 0 {
					sb.WriteByte(byte(c) | 0x20)
				} else {
					sb.WriteByte(byte(c) & 0xDF)
				}
			}
			tests = append(tests, typeProp{Value: sb.String(), Output: prop + ":" + opt + "\r\n"})
		}
	}

	tests = append(tests, typeProp{Value: "xxOTHERxx", Error: ErrInvalidValue})

	testProps[T, PT](t, tests)
}

func TestPropAction(t *testing.T) {
	testPropOptions[PropAction](t, "ACTION", "AUDIO", "DISPLAY", "EMAIL")
}

func TestPropAttachment(t *testing.T) {
	testProps[PropAttachment](t, []typeProp{
		{ // 1
			Value:  "http://example.com",
			Output: "ATTACH:http://example.com\r\n",
		},
		{ // 2
			Value:  "http://a%:b@example.com",
			Error:  url.EscapeError("%"),
			Output: "ATTACH:http://example.com\r\n",
		},
		{ // 3
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "FMTTYPE"},
				{Type: tokenParamValue, Data: "A/B"},
			},
			Output: "ATTACH;FMTTYPE=A/B:http://example.com\r\n",
		},
		{ // 4
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "FMTTYPE"},
				{Type: tokenParamValue, Data: "A/B"},
				{Type: tokenParamName, Data: "FMTTYPE"},
				{Type: tokenParamValue, Data: "C/D"},
			},
			Error: ErrDuplicateParam,
		},
		{ // 5
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "FMTTYPE"},
				{Type: tokenParamValue, Data: "A"},
			},
			Error: ErrInvalidParam,
		},
		{ // 6
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "VALUE"},
				{Type: tokenParamValue, Data: "URI"},
			},
			Output: "ATTACH:http://example.com\r\n",
		},
		{ // 7
			Value: "aHR0cDovL2V4YW1wbGUuY29tCg==",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "VALUE"},
			},
			Error: ErrInvalidValue,
		},
		{ // 8
			Value: "aHR0cDovL2V4YW1wbGUuY29tCg==",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "VALUE"},
				{Type: tokenParamValue, Data: "BINARY"},
			},
			Error: ErrInvalidEncoding,
		},
		{ // 9
			Value: "aHR0cDovL2V4YW1wbGUuY29tCg==",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "VALUE"},
				{Type: tokenParamValue, Data: "BINARY"},
				{Type: tokenParamName, Data: "VALUE"},
				{Type: tokenParamValue, Data: "URI"},
			},
			Error: ErrDuplicateParam,
		},
		{ // 10
			Value: "aHR0cDovL2V4YW1wbGUuY29tCg==",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "VALUE"},
				{Type: tokenParamValue, Data: "BINARY"},
				{Type: tokenParamName, Data: "ENCODING"},
				{Type: tokenParamValue, Data: "BASE64"},
			},
			Output: "ATTACH;VALUE=BINARY;ENCODING=BASE64:aHR0cDovL2V4YW1wbGUuY29tCg==\r\n",
		},
		{ // 11
			Value: "aHR0cDovL2V4YW1wbGUuY29tCg==",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "VALUE"},
				{Type: tokenParamValue, Data: "OTHER"},
			},
			Error: ErrInvalidValue,
		},
	})
}

func TestPropAttendee(t *testing.T) {
	testProps[PropAttendee](t, []typeProp{
		{ // 1
			Value:  "http://example.com",
			Output: "ATTENDEE:http://example.com\r\n",
		},
		{ // 2
			Value:  "http://a%:b@example.com",
			Error:  url.EscapeError("%"),
			Output: "ATTENDEE:http://example.com\r\n",
		},
		{ // 3
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "KEY"},
				{Type: tokenParamValue, Data: "VALUE"},
			},
			Output: "ATTENDEE:http://example.com\r\n",
		},
		{ // 4
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "CUTYPE"},
				{Type: tokenParamValue, Data: "INDIVIDUAL"},
			},
			Output: "ATTENDEE;CUTYPE=INDIVIDUAL:http://example.com\r\n",
		},
		{ // 5
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "CUTYPE"},
				{Type: tokenParamValue, Data: "INDIVIDUAL"},
				{Type: tokenParamName, Data: "CUTYPE"},
				{Type: tokenParamValue, Data: "GROUP"},
			},
			Error:  ErrDuplicateParam,
			Output: "ATTENDEE;CUTYPE=INDIVIDUAL:http://example.com\r\n",
		},
		{ // 6
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "CUTYPE"},
				{Type: tokenParamValue, Data: "INDIVIDUAL"},
				{Type: tokenParamValue, Data: "GROUP"},
			},
			Error:  ErrInvalidParam,
			Output: "ATTENDEE;http://example.com\r\n",
		},
		{ // 7
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "MEMBER"},
				{Type: tokenParamQuotedValue, Data: "a"},
			},
			Output: "ATTENDEE;MEMBER=\"a\":http://example.com\r\n",
		},
		{ // 8
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "MEMBER"},
				{Type: tokenParamQuotedValue, Data: "a"},
				{Type: tokenParamQuotedValue, Data: "b"},
			},
			Output: "ATTENDEE;MEMBER=\"a\",\"b\":http://example.com\r\n",
		},
		{ // 9
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "MEMBER"},
				{Type: tokenParamQuotedValue, Data: "a"},
				{Type: tokenParamName, Data: "MEMBER"},
				{Type: tokenParamQuotedValue, Data: "b"},
			},
			Error:  ErrDuplicateParam,
			Output: "ATTENDEE;MEMBER=\"a\":http://example.com\r\n",
		},
		{ // 10
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "MEMBER"},
				{Type: tokenParamValue, Data: "a"},
			},
			Error:  ErrInvalidParam,
			Output: "ATTENDEE:http://example.com\r\n",
		},
		{ // 11
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "ROLE"},
				{Type: tokenParamValue, Data: "CHAIR"},
			},
			Output: "ATTENDEE;ROLE=CHAIR:http://example.com\r\n",
		},
		{ // 12
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "ROLE"},
				{Type: tokenParamValue, Data: "INDIVIDUAL"},
				{Type: tokenParamName, Data: "ROLE"},
				{Type: tokenParamValue, Data: "GROUP"},
			},
			Error:  ErrDuplicateParam,
			Output: "ATTENDEE;ROLE=CHAIR:http://example.com\r\n",
		},
		{ // 13
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "ROLE"},
				{Type: tokenParamValue, Data: "CHAIR"},
				{Type: tokenParamValue, Data: "REQ-PARTICIPANT"},
			},
			Error:  ErrInvalidParam,
			Output: "ATTENDEE;http://example.com\r\n",
		},
		{ // 14
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "PARTSTAT"},
				{Type: tokenParamValue, Data: "ACCEPTED"},
			},
			Output: "ATTENDEE;PARTSTAT=ACCEPTED:http://example.com\r\n",
		},
		{ // 15
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "PARTSTAT"},
				{Type: tokenParamValue, Data: "ACCEPTED"},
				{Type: tokenParamName, Data: "PARTSTAT"},
				{Type: tokenParamValue, Data: "DECLINED"},
			},
			Error:  ErrDuplicateParam,
			Output: "ATTENDEE;PARTSTAT=ACCEPTED:http://example.com\r\n",
		},
		{ // 16
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "PARTSTAT"},
				{Type: tokenParamValue, Data: "ACCEPTED"},
				{Type: tokenParamValue, Data: "DECLINED"},
			},
			Error:  ErrInvalidParam,
			Output: "ATTENDEE;http://example.com\r\n",
		},
		{ // 17
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "RSVP"},
				{Type: tokenParamValue, Data: "TRUE"},
			},
			Output: "ATTENDEE;RSVP=TRUE:http://example.com\r\n",
		},
		{ // 18
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "RSVP"},
				{Type: tokenParamValue, Data: "TRUE"},
				{Type: tokenParamName, Data: "RSVP"},
				{Type: tokenParamValue, Data: "FALSE"},
			},
			Error:  ErrDuplicateParam,
			Output: "ATTENDEE;RSVP=TRUE:http://example.com\r\n",
		},
		{ // 19
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "RSVP"},
				{Type: tokenParamValue, Data: "TRUE"},
				{Type: tokenParamValue, Data: "FALSE"},
			},
			Error:  ErrInvalidParam,
			Output: "ATTENDEE;http://example.com\r\n",
		},
		{ // 20
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "DELEGATED-TO"},
				{Type: tokenParamQuotedValue, Data: "http://delegate.com"},
			},
			Output: "ATTENDEE;DELEGATED-TO=\"http://delegate.com\":http://example.com\r\n",
		},
		{ // 21
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "DELEGATED-TO"},
				{Type: tokenParamQuotedValue, Data: "http://delegate.com"},
				{Type: tokenParamQuotedValue, Data: "http://to.com"},
			},
			Output: "ATTENDEE;DELEGATED-TO=\"http://delegate.com\",\"http://to.com\":http://example.com\r\n",
		},
		{ // 22
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "DELEGATED-TO"},
				{Type: tokenParamQuotedValue, Data: "http://delegate.com"},
				{Type: tokenParamName, Data: "DELEGATED-TO"},
				{Type: tokenParamQuotedValue, Data: "http://to.com"},
			},
			Error:  ErrDuplicateParam,
			Output: "ATTENDEE;DELEGATED-TO=\"http://delegate.com\":http://example.com\r\n",
		},
		{ // 23
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "DELEGATED-TO"},
				{Type: tokenParamQuotedValue, Data: "http://a%:b@delegate.com"},
			},
			Error:  url.EscapeError("%"),
			Output: "ATTENDEE;http://example.com\r\n",
		},
		{ // 24
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "DELEGATED-FROM"},
				{Type: tokenParamQuotedValue, Data: "http://delegate.com"},
			},
			Output: "ATTENDEE;DELEGATED-FROM=\"http://delegate.com\":http://example.com\r\n",
		},
		{ // 25
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "DELEGATED-FROM"},
				{Type: tokenParamQuotedValue, Data: "http://delegate.com"},
				{Type: tokenParamQuotedValue, Data: "http://to.com"},
			},
			Output: "ATTENDEE;DELEGATED-FROM=\"http://delegate.com\",\"http://to.com\":http://example.com\r\n",
		},
		{ // 26
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "DELEGATED-FROM"},
				{Type: tokenParamQuotedValue, Data: "http://delegate.com"},
				{Type: tokenParamName, Data: "DELEGATED-FROM"},
				{Type: tokenParamQuotedValue, Data: "http://to.com"},
			},
			Error:  ErrDuplicateParam,
			Output: "ATTENDEE;DELEGATED-FROM=\"http://delegate.com\":http://example.com\r\n",
		},
		{ // 27
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "DELEGATED-FROM"},
				{Type: tokenParamQuotedValue, Data: "http://a%:b@delegate.com"},
			},
			Error:  url.EscapeError("%"),
			Output: "ATTENDEE;http://example.com\r\n",
		},
		{ // 28
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "SENT-BY"},
				{Type: tokenParamQuotedValue, Data: "a"},
			},
			Output: "ATTENDEE;SENT-BY=\"a\":http://example.com\r\n",
		},
		{ // 29
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "SENT-BY"},
				{Type: tokenParamQuotedValue, Data: "a"},
				{Type: tokenParamQuotedValue, Data: "b"},
			},
			Error:  ErrInvalidParam,
			Output: "ATTENDEE:http://example.com\r\n",
		},
		{ // 30
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "SENT-BY"},
				{Type: tokenParamQuotedValue, Data: "a"},
				{Type: tokenParamName, Data: "SENT-BY"},
				{Type: tokenParamQuotedValue, Data: "b"},
			},
			Error:  ErrDuplicateParam,
			Output: "ATTENDEE;SENT-BY=\"a\":http://example.com\r\n",
		},
		{ // 31
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "SENT-BY"},
				{Type: tokenParamValue, Data: "a"},
			},
			Error:  ErrInvalidParam,
			Output: "ATTENDEE:http://example.com\r\n",
		},
		{ // 32
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "CN"},
				{Type: tokenParamValue, Data: "a"},
			},
			Output: "ATTENDEE;CN=a:http://example.com\r\n",
		},
		{ // 33
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "CN"},
				{Type: tokenParamQuotedValue, Data: "a"},
				{Type: tokenParamQuotedValue, Data: "b"},
			},
			Error:  ErrInvalidParam,
			Output: "ATTENDEE:http://example.com\r\n",
		},
		{ // 34
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "CN"},
				{Type: tokenParamQuotedValue, Data: "a"},
				{Type: tokenParamName, Data: "CN"},
				{Type: tokenParamQuotedValue, Data: "b"},
			},
			Error:  ErrDuplicateParam,
			Output: "ATTENDEE;SENT-BY=\"a\":http://example.com\r\n",
		},
		{ // 35
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "DIR"},
				{Type: tokenParamQuotedValue, Data: "a"},
			},
			Output: "ATTENDEE;DIR=\"a\":http://example.com\r\n",
		},
		{ // 36
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "DIR"},
				{Type: tokenParamQuotedValue, Data: "a"},
				{Type: tokenParamQuotedValue, Data: "b"},
			},
			Error:  ErrInvalidParam,
			Output: "ATTENDEE:http://example.com\r\n",
		},
		{ // 37
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "DIR"},
				{Type: tokenParamQuotedValue, Data: "a"},
				{Type: tokenParamName, Data: "DIR"},
				{Type: tokenParamQuotedValue, Data: "b"},
			},
			Error:  ErrDuplicateParam,
			Output: "ATTENDEE;DIR=\"a\":http://example.com\r\n",
		},
		{ // 38
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "DIR"},
				{Type: tokenParamValue, Data: "a"},
			},
			Error:  ErrInvalidParam,
			Output: "ATTENDEE:http://example.com\r\n",
		},
		{ // 39
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "LANGUAGE"},
				{Type: tokenParamValue, Data: "a"},
			},
			Output: "ATTENDEE;LANGUAGE=a:http://example.com\r\n",
		},
		{ // 40
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "LANGUAGE"},
				{Type: tokenParamValue, Data: "a"},
				{Type: tokenParamValue, Data: "b"},
			},
			Error:  ErrInvalidParam,
			Output: "ATTENDEE:http://example.com\r\n",
		},
		{ // 41
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "LANGUAGE"},
				{Type: tokenParamValue, Data: "a"},
				{Type: tokenParamName, Data: "LANGUAGE"},
				{Type: tokenParamValue, Data: "b"},
			},
			Error:  ErrDuplicateParam,
			Output: "ATTENDEE;LANGUAGE=a:http://example.com\r\n",
		},
	})
}

func TestPropCalendarScale(t *testing.T) {
	testProps[PropCalendarScale](t, []typeProp{
		{ // 1
			Value:  "GREGORIAN",
			Output: "CALSCALE:GREGORIAN\r\n",
		},
		{ // 2
			Value:  "UNKNOWN",
			Error:  ErrInvalidValue,
			Output: "CALSCALE:\r\n",
		},
	})
}

func TestPropCategories(t *testing.T) {
	testProps[PropCategories](t, []typeProp{
		{ // 1
			Value:  "text",
			Output: "CATEGORIES:text\r\n",
		},
		{ // 2
			Value:  "text;",
			Error:  ErrInvalidText,
			Output: "CALSCALE:\r\n",
		},
		{ // 3
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "LANGUAGE"},
				{Type: tokenParamValue, Data: "a"},
			},
			Output: "CATEGORIES;LANGUAGE=a:text\r\n",
		},
		{ // 4
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "LANGUAGE"},
				{Type: tokenParamValue, Data: "a"},
				{Type: tokenParamValue, Data: "b"},
			},
			Error:  ErrInvalidParam,
			Output: "CATEGORIES:text\r\n",
		},
		{ // 5
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "LANGUAGE"},
				{Type: tokenParamValue, Data: "a"},
				{Type: tokenParamName, Data: "LANGUAGE"},
				{Type: tokenParamValue, Data: "b"},
			},
			Error:  ErrDuplicateParam,
			Output: "CATEGORIES;LANGUAGE=a:text\r\n",
		},
		{ // 6
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "OTHER"},
				{Type: tokenParamValue, Data: "a"},
			},
			Output: "CATEGORIES:text\r\n",
		},
	})
}

func TestPropClass(t *testing.T) {
	testPropOptions[PropClass](t, "CLASS", "PUBLIC", "PRIVATE", "CONFIDENTIAL")
}

func TestPropComment(t *testing.T) {
	testProps[PropComment](t, []typeProp{
		{ // 1
			Value:  "text",
			Output: "COMMENT:text\r\n",
		},
		{ // 2
			Value:  "text;",
			Error:  ErrInvalidText,
			Output: "COMMENT:\r\n",
		},
		{ // 3
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "ALTREP"},
				{Type: tokenParamQuotedValue, Data: "http://example.com"},
			},
			Output: "COMMENT;ALTREP=\"http://example.com\":text\r\n",
		},
		{ // 4
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "ALTREP"},
				{Type: tokenParamQuotedValue, Data: "http://example.com"},
				{Type: tokenParamQuotedValue, Data: "http://another.com"},
			},
			Error:  ErrInvalidParam,
			Output: "COMMENT;ALTREP=\"http://example.com\":text\r\n",
		},
		{ // 5
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "ALTREP"},
				{Type: tokenParamQuotedValue, Data: "http://example.com"},
				{Type: tokenParamName, Data: "ALTREP"},
				{Type: tokenParamQuotedValue, Data: "http://another.com"},
			},
			Error:  ErrDuplicateParam,
			Output: "COMMENT;ALTREP=\"http://example.com\":text\r\n",
		},
		{ // 6
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "ALTREP"},
				{Type: tokenParamValue, Data: "http://example.com"},
			},
			Error:  ErrInvalidParam,
			Output: "COMMENT:text\r\n",
		},
		{ // 7
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "LANGUAGE"},
				{Type: tokenParamValue, Data: "a"},
			},
			Output: "COMMENT;LANGUAGE=a:text\r\n",
		},
		{ // 8
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "LANGUAGE"},
				{Type: tokenParamValue, Data: "a"},
				{Type: tokenParamValue, Data: "b"},
			},
			Error:  ErrInvalidParam,
			Output: "COMMENT:text\r\n",
		},
		{ // 9
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "LANGUAGE"},
				{Type: tokenParamValue, Data: "a"},
				{Type: tokenParamName, Data: "LANGUAGE"},
				{Type: tokenParamValue, Data: "b"},
			},
			Error:  ErrDuplicateParam,
			Output: "COMMENT;LANGUAGE=a:text\r\n",
		},
		{ // 10
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "OTHER"},
				{Type: tokenParamValue, Data: "a"},
			},
			Output: "COMMENT:text\r\n",
		},
	})
}

func TestPropCompleted(t *testing.T) {
	testProps[PropCompleted](t, []typeProp{
		{ // 1
			Value:  "20011225T131415",
			Output: "COMPLETED:20011225T131415\r\n",
		},
		{ // 2
			Value: "20011240T131415",
			Error: &time.ParseError{
				Layout:  "20060102T150405",
				Value:   "20011240T131415",
				Message: ": day out of range",
			},
			Output: "COMPLETED:\r\n",
		},
		{ // 3
			Value: "20011225T131415",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "OTHER"},
				{Type: tokenParamValue, Data: "a"},
			},
			Output: "COMPLETED:20011225T131415\r\n",
		},
	})
}

func TestPropContact(t *testing.T) {
	testProps[PropContact](t, []typeProp{
		{ // 1
			Value:  "text",
			Output: "CONTACT:text\r\n",
		},
		{ // 2
			Value:  "text;",
			Error:  ErrInvalidText,
			Output: "CONTACT:\r\n",
		},
		{ // 3
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "ALTREP"},
				{Type: tokenParamQuotedValue, Data: "http://example.com"},
			},
			Output: "CONTACT;ALTREP=\"http://example.com\":text\r\n",
		},
		{ // 4
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "ALTREP"},
				{Type: tokenParamQuotedValue, Data: "http://example.com"},
				{Type: tokenParamQuotedValue, Data: "http://another.com"},
			},
			Error:  ErrInvalidParam,
			Output: "CONTACT;ALTREP=\"http://example.com\":text\r\n",
		},
		{ // 5
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "ALTREP"},
				{Type: tokenParamQuotedValue, Data: "http://example.com"},
				{Type: tokenParamName, Data: "ALTREP"},
				{Type: tokenParamQuotedValue, Data: "http://another.com"},
			},
			Error:  ErrDuplicateParam,
			Output: "CONTACT;ALTREP=\"http://example.com\":text\r\n",
		},
		{ // 6
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "ALTREP"},
				{Type: tokenParamValue, Data: "http://example.com"},
			},
			Error:  ErrInvalidParam,
			Output: "CONTACT:text\r\n",
		},
		{ // 7
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "LANGUAGE"},
				{Type: tokenParamValue, Data: "a"},
			},
			Output: "CONTACT;LANGUAGE=a:text\r\n",
		},
		{ // 8
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "LANGUAGE"},
				{Type: tokenParamValue, Data: "a"},
				{Type: tokenParamValue, Data: "b"},
			},
			Error:  ErrInvalidParam,
			Output: "CONTACT:text\r\n",
		},
		{ // 9
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "LANGUAGE"},
				{Type: tokenParamValue, Data: "a"},
				{Type: tokenParamName, Data: "LANGUAGE"},
				{Type: tokenParamValue, Data: "b"},
			},
			Error:  ErrDuplicateParam,
			Output: "CONTACT;LANGUAGE=a:text\r\n",
		},
		{ // 10
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "OTHER"},
				{Type: tokenParamValue, Data: "a"},
			},
			Output: "CONTACT:text\r\n",
		},
	})
}

func TestPropCreated(t *testing.T) {
	testProps[PropCreated](t, []typeProp{
		{ // 1
			Value:  "20011225T131415",
			Output: "CREATED:20011225T131415\r\n",
		},
		{ // 2
			Value: "20011240T131415",
			Error: &time.ParseError{
				Layout:  "20060102T150405",
				Value:   "20011240T131415",
				Message: ": day out of range",
			},
			Output: "CREATED:\r\n",
		},
		{ // 3
			Value: "20011225T131415",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "OTHER"},
				{Type: tokenParamValue, Data: "a"},
			},
			Output: "CREATED:20011225T131415\r\n",
		},
	})
}

func TestPropDescription(t *testing.T) {
	testProps[PropDescription](t, []typeProp{
		{ // 1
			Value:  "text",
			Output: "DESCRIPTION:text\r\n",
		},
		{ // 2
			Value:  "text;",
			Error:  ErrInvalidText,
			Output: "DESCRIPTION:\r\n",
		},
		{ // 3
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "ALTREP"},
				{Type: tokenParamQuotedValue, Data: "http://example.com"},
			},
			Output: "DESCRIPTION;ALTREP=\"http://example.com\":text\r\n",
		},
		{ // 4
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "ALTREP"},
				{Type: tokenParamQuotedValue, Data: "http://example.com"},
				{Type: tokenParamQuotedValue, Data: "http://another.com"},
			},
			Error:  ErrInvalidParam,
			Output: "DESCRIPTION;ALTREP=\"http://example.com\":text\r\n",
		},
		{ // 5
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "ALTREP"},
				{Type: tokenParamQuotedValue, Data: "http://example.com"},
				{Type: tokenParamName, Data: "ALTREP"},
				{Type: tokenParamQuotedValue, Data: "http://another.com"},
			},
			Error:  ErrDuplicateParam,
			Output: "DESCRIPTION;ALTREP=\"http://example.com\":text\r\n",
		},
		{ // 6
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "ALTREP"},
				{Type: tokenParamValue, Data: "http://example.com"},
			},
			Error:  ErrInvalidParam,
			Output: "DESCRIPTION:text\r\n",
		},
		{ // 7
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "LANGUAGE"},
				{Type: tokenParamValue, Data: "a"},
			},
			Output: "DESCRIPTION;LANGUAGE=a:text\r\n",
		},
		{ // 8
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "LANGUAGE"},
				{Type: tokenParamValue, Data: "a"},
				{Type: tokenParamValue, Data: "b"},
			},
			Error:  ErrInvalidParam,
			Output: "DESCRIPTION:text\r\n",
		},
		{ // 9
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "LANGUAGE"},
				{Type: tokenParamValue, Data: "a"},
				{Type: tokenParamName, Data: "LANGUAGE"},
				{Type: tokenParamValue, Data: "b"},
			},
			Error:  ErrDuplicateParam,
			Output: "DESCRIPTION;LANGUAGE=a:text\r\n",
		},
		{ // 10
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "OTHER"},
				{Type: tokenParamValue, Data: "a"},
			},
			Output: "DESCRIPTION:text\r\n",
		},
	})
}

func TestPropDateTimeEnd(t *testing.T) {
	testProps[PropDateTimeEnd](t, []typeProp{
		{ // 1
			Value:  "20011225T131415",
			Output: "DTEND:20011225T131415\r\n",
		},
		{ // 2
			Value: "20011240T131415",
			Error: &time.ParseError{
				Layout:  "20060102T150405",
				Value:   "20011240T131415",
				Message: ": day out of range",
			},
			Output: "DTEND:\r\n",
		},
		{ // 3
			Value: "20011225T131415",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "VALUE"},
				{Type: tokenParamValue, Data: "DATE-TIME"},
			},
			Output: "DTEND:20011225T131415\r\n",
		},
		{ // 4
			Value: "20011225T131415",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "VALUE"},
				{Type: tokenParamValue, Data: "DATE-TIME"},
				{Type: tokenParamValue, Data: "DATE"},
			},
			Error:  ErrInvalidValue,
			Output: "DTEND:\r\n",
		},
		{ // 5
			Value: "20011225T131415",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "VALUE"},
				{Type: tokenParamValue, Data: "DATE-TIME"},
				{Type: tokenParamName, Data: "VALUE"},
				{Type: tokenParamValue, Data: "DATE"},
			},
			Error:  ErrDuplicateParam,
			Output: "DTEND:\r\n",
		},
		{ // 6
			Value: "20011225T131415",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "VALUE"},
				{Type: tokenParamValue, Data: "DATE"},
			},
			Error: &time.ParseError{
				Layout:    "20060102",
				Value:     "20011225T131415",
				ValueElem: "T131415",
				Message:   ": extra text: \"T131415\"",
			},
			Output: "DTEND:\r\n",
		},
		{ // 7
			Value: "20011225",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "VALUE"},
				{Type: tokenParamValue, Data: "DATE"},
			},
			Output: "DTEND;VALUE=DATE:20011225\r\n",
		},
		{ // 8
			Value: "20011225",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "VALUE"},
				{Type: tokenParamValue, Data: "UNKNOWN"},
			},
			Error:  ErrInvalidValue,
			Output: "DTEND:\r\n",
		},
		{ // 9
			Value: "20011225T131415",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "OTHER"},
				{Type: tokenParamValue, Data: "a"},
			},
			Output: "DTEND:20011225T131415\r\n",
		},
	})
}

func TestPropDateTimeStamp(t *testing.T) {
	testProps[PropDateTimeStamp](t, []typeProp{
		{ // 1
			Value:  "20011225T131415",
			Output: "DTSTAMP:20011225T131415\r\n",
		},
		{ // 2
			Value: "20011240T131415",
			Error: &time.ParseError{
				Layout:  "20060102T150405",
				Value:   "20011240T131415",
				Message: ": day out of range",
			},
			Output: "DTSTAMP:\r\n",
		},
		{ // 3
			Value: "20011225T131415",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "OTHER"},
				{Type: tokenParamValue, Data: "a"},
			},
			Output: "DTSTAMP:20011225T131415\r\n",
		},
	})
}

func TestPropDateTimeStart(t *testing.T) {
	testProps[PropDateTimeStart](t, []typeProp{
		{ // 1
			Value:  "20011225T131415",
			Output: "DTSTART:20011225T131415\r\n",
		},
		{ // 2
			Value: "20011240T131415",
			Error: &time.ParseError{
				Layout:  "20060102T150405",
				Value:   "20011240T131415",
				Message: ": day out of range",
			},
			Output: "DTSTART:\r\n",
		},
		{ // 3
			Value: "20011225T131415",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "VALUE"},
				{Type: tokenParamValue, Data: "DATE-TIME"},
			},
			Output: "DTSTART:20011225T131415\r\n",
		},
		{ // 4
			Value: "20011225T131415",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "VALUE"},
				{Type: tokenParamValue, Data: "DATE-TIME"},
				{Type: tokenParamValue, Data: "DATE"},
			},
			Error:  ErrInvalidValue,
			Output: "DTSTART:\r\n",
		},
		{ // 5
			Value: "20011225T131415",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "VALUE"},
				{Type: tokenParamValue, Data: "DATE-TIME"},
				{Type: tokenParamName, Data: "VALUE"},
				{Type: tokenParamValue, Data: "DATE"},
			},
			Error:  ErrDuplicateParam,
			Output: "DTSTART:\r\n",
		},
		{ // 6
			Value: "20011225T131415",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "VALUE"},
				{Type: tokenParamValue, Data: "DATE"},
			},
			Error: &time.ParseError{
				Layout:    "20060102",
				Value:     "20011225T131415",
				ValueElem: "T131415",
				Message:   ": extra text: \"T131415\"",
			},
			Output: "DSTART:\r\n",
		},
		{ // 7
			Value: "20011225",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "VALUE"},
				{Type: tokenParamValue, Data: "DATE"},
			},
			Output: "DTSTART;VALUE=DATE:20011225\r\n",
		},
		{ // 8
			Value: "20011225",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "VALUE"},
				{Type: tokenParamValue, Data: "UNKNOWN"},
			},
			Error:  ErrInvalidValue,
			Output: "DTSTART:\r\n",
		},
		{ // 9
			Value: "20011225T131415",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "OTHER"},
				{Type: tokenParamValue, Data: "a"},
			},
			Output: "DTSTART:20011225T131415\r\n",
		},
	})
}

func TestPropDue(t *testing.T) {
	testProps[PropDue](t, []typeProp{
		{ // 1
			Value:  "20011225T131415",
			Output: "DUE:20011225T131415\r\n",
		},
		{ // 2
			Value: "20011240T131415",
			Error: &time.ParseError{
				Layout:  "20060102T150405",
				Value:   "20011240T131415",
				Message: ": day out of range",
			},
			Output: "DUE:\r\n",
		},
		{ // 3
			Value: "20011225T131415",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "VALUE"},
				{Type: tokenParamValue, Data: "DATE-TIME"},
			},
			Output: "DUE:20011225T131415\r\n",
		},
		{ // 4
			Value: "20011225T131415",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "VALUE"},
				{Type: tokenParamValue, Data: "DATE-TIME"},
				{Type: tokenParamValue, Data: "DATE"},
			},
			Error:  ErrInvalidValue,
			Output: "DUE:\r\n",
		},
		{ // 5
			Value: "20011225T131415",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "VALUE"},
				{Type: tokenParamValue, Data: "DATE-TIME"},
				{Type: tokenParamName, Data: "VALUE"},
				{Type: tokenParamValue, Data: "DATE"},
			},
			Error:  ErrDuplicateParam,
			Output: "DUE:\r\n",
		},
		{ // 6
			Value: "20011225T131415",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "VALUE"},
				{Type: tokenParamValue, Data: "DATE"},
			},
			Error: &time.ParseError{
				Layout:    "20060102",
				Value:     "20011225T131415",
				ValueElem: "T131415",
				Message:   ": extra text: \"T131415\"",
			},
			Output: "DUE:\r\n",
		},
		{ // 7
			Value: "20011225",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "VALUE"},
				{Type: tokenParamValue, Data: "DATE"},
			},
			Output: "DUE;VALUE=DATE:20011225\r\n",
		},
		{ // 8
			Value: "20011225",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "VALUE"},
				{Type: tokenParamValue, Data: "UNKNOWN"},
			},
			Error:  ErrInvalidValue,
			Output: "DUE:\r\n",
		},
		{ // 9
			Value: "20011225T131415",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "OTHER"},
				{Type: tokenParamValue, Data: "a"},
			},
			Output: "DUE:20011225T131415\r\n",
		},
	})
}

func TestPropDuration(t *testing.T) {
	testProps[PropDuration](t, []typeProp{
		{ // 1
			Value:  "P1W",
			Output: "DURATION:P1W\r\n",
		},
		{ // 2
			Value:  "PT2W3M4S",
			Error:  ErrInvalidDuration,
			Output: "DURATION:\r\n",
		},
		{ // 3
			Value: "P1W",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "OTHER"},
				{Type: tokenParamValue, Data: "a"},
			},
			Output: "DURATION:P1W\r\n",
		},
	})
}

func TestPropExceptionDateTime(t *testing.T) {
	testProps[PropExceptionDateTime](t, []typeProp{
		{ // 1
			Value:  "20011225T131415",
			Output: "EXDATE:20011225T131415\r\n",
		},
		{ // 2
			Value: "20011240T131415",
			Error: &time.ParseError{
				Layout:  "20060102T150405",
				Value:   "20011240T131415",
				Message: ": day out of range",
			},
			Output: "EXDATE:\r\n",
		},
		{ // 3
			Value: "20011225T131415",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "VALUE"},
				{Type: tokenParamValue, Data: "DATE-TIME"},
			},
			Output: "EXDATE:20011225T131415\r\n",
		},
		{ // 4
			Value: "20011225T131415",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "VALUE"},
				{Type: tokenParamValue, Data: "DATE-TIME"},
				{Type: tokenParamValue, Data: "DATE"},
			},
			Error:  ErrInvalidValue,
			Output: "EXDATE:\r\n",
		},
		{ // 5
			Value: "20011225T131415",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "VALUE"},
				{Type: tokenParamValue, Data: "DATE-TIME"},
				{Type: tokenParamName, Data: "VALUE"},
				{Type: tokenParamValue, Data: "DATE"},
			},
			Error:  ErrDuplicateParam,
			Output: "EXDATE:\r\n",
		},
		{ // 6
			Value: "20011225T131415",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "VALUE"},
				{Type: tokenParamValue, Data: "DATE"},
			},
			Error: &time.ParseError{
				Layout:    "20060102",
				Value:     "20011225T131415",
				ValueElem: "T131415",
				Message:   ": extra text: \"T131415\"",
			},
			Output: "EXDATE:\r\n",
		},
		{ // 7
			Value: "20011225",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "VALUE"},
				{Type: tokenParamValue, Data: "DATE"},
			},
			Output: "EXDATE;VALUE=DATE:20011225\r\n",
		},
		{ // 8
			Value: "20011225",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "VALUE"},
				{Type: tokenParamValue, Data: "UNKNOWN"},
			},
			Error:  ErrInvalidValue,
			Output: "EXDATE:\r\n",
		},
		{ // 9
			Value: "20011225T131415",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "OTHER"},
				{Type: tokenParamValue, Data: "a"},
			},
			Output: "EXDATE:20011225T131415\r\n",
		},
	})
}

func TestPropFreeBusy(t *testing.T) {
	testProps[PropFreeBusy](t, []typeProp{
		{ // 1
			Value:  "19970101T180000Z/19970102T070000Z",
			Output: "FREEBUSY:19970101T180000Z/19970102T070000Z\r\n",
		},
		{ // 2
			Value:  "19970101T180000Z",
			Error:  ErrInvalidPeriod,
			Output: "FREEBUSY:\r\n",
		},
		{ // 3
			Value: "19970101T180000Z/19970102T070000Z",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "FBTYPE"},
				{Type: tokenParamValue, Data: "FREE"},
			},
			Output: "FREEBUSY;FBTYPE=FREE:19970101T180000Z/19970102T070000Z\r\n",
		},
		{ // 4
			Value: "19970101T180000Z/19970102T070000Z",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "FBTYPE"},
				{Type: tokenParamValue, Data: "FREE"},
				{Type: tokenParamValue, Data: "BUSY"},
			},
			Error:  ErrInvalidParam,
			Output: "FREEBUSY:19970101T180000Z/19970102T070000Z\r\n",
		},
		{ // 5
			Value: "19970101T180000Z/19970102T070000Z",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "FBTYPE"},
				{Type: tokenParamValue, Data: "FREE"},
				{Type: tokenParamName, Data: "FBTYPE"},
				{Type: tokenParamValue, Data: "BUSY"},
			},
			Error:  ErrDuplicateParam,
			Output: "FREEBUSY:19970101T180000Z/19970102T070000Z\r\n",
		},
		{ // 6
			Value: "19970101T180000Z/19970102T070000Z",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "OTHER"},
				{Type: tokenParamValue, Data: "a"},
			},
			Output: "FREEBUSY:19970101T180000Z/19970102T070000Z\r\n",
		},
	})
}

func TestPropGeo(t *testing.T) {
	testProps[PropGeo](t, []typeProp{
		{ // 1
			Value:  "1;2",
			Output: "GEO:1;2\r\n",
		},
		{ // 2
			Value:  "1",
			Error:  ErrInvalidTFloat,
			Output: "GEO:\r\n",
		},
		{ // 3
			Value: "1;2",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "OTHER"},
				{Type: tokenParamValue, Data: "a"},
			},
			Output: "GEO:1;2\r\n",
		},
	})
}

func TestPropLastModified(t *testing.T) {
	testProps[PropLastModified](t, []typeProp{
		{ // 1
			Value:  "20011225T131415",
			Output: "LAST-MODIFIED:20011225T131415\r\n",
		},
		{ // 2
			Value: "20011240T131415",
			Error: &time.ParseError{
				Layout:  "20060102T150405",
				Value:   "20011240T131415",
				Message: ": day out of range",
			},
			Output: "LAST-MODIFIED:\r\n",
		},
		{ // 3
			Value: "20011225T131415",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "OTHER"},
				{Type: tokenParamValue, Data: "a"},
			},
			Output: "LAST-MODIFIED:20011225T131415\r\n",
		},
	})
}

func TestPropLocation(t *testing.T) {
	testProps[PropLocation](t, []typeProp{
		{ // 1
			Value:  "text",
			Output: "LOCATION:text\r\n",
		},
		{ // 2
			Value:  "text;",
			Error:  ErrInvalidText,
			Output: "LOCATION:\r\n",
		},
		{ // 3
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "ALTREP"},
				{Type: tokenParamQuotedValue, Data: "http://example.com"},
			},
			Output: "LOCATION;ALTREP=\"http://example.com\":text\r\n",
		},
		{ // 4
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "ALTREP"},
				{Type: tokenParamQuotedValue, Data: "http://example.com"},
				{Type: tokenParamQuotedValue, Data: "http://another.com"},
			},
			Error:  ErrInvalidParam,
			Output: "LOCATION;ALTREP=\"http://example.com\":text\r\n",
		},
		{ // 5
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "ALTREP"},
				{Type: tokenParamQuotedValue, Data: "http://example.com"},
				{Type: tokenParamName, Data: "ALTREP"},
				{Type: tokenParamQuotedValue, Data: "http://another.com"},
			},
			Error:  ErrDuplicateParam,
			Output: "LOCATION;ALTREP=\"http://example.com\":text\r\n",
		},
		{ // 6
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "ALTREP"},
				{Type: tokenParamValue, Data: "http://example.com"},
			},
			Error:  ErrInvalidParam,
			Output: "LOCATION:text\r\n",
		},
		{ // 7
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "LANGUAGE"},
				{Type: tokenParamValue, Data: "a"},
			},
			Output: "LOCATION;LANGUAGE=a:text\r\n",
		},
		{ // 8
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "LANGUAGE"},
				{Type: tokenParamValue, Data: "a"},
				{Type: tokenParamValue, Data: "b"},
			},
			Error:  ErrInvalidParam,
			Output: "LOCATION:text\r\n",
		},
		{ // 9
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "LANGUAGE"},
				{Type: tokenParamValue, Data: "a"},
				{Type: tokenParamName, Data: "LANGUAGE"},
				{Type: tokenParamValue, Data: "b"},
			},
			Error:  ErrDuplicateParam,
			Output: "LOCATION;LANGUAGE=a:text\r\n",
		},
		{ // 10
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "OTHER"},
				{Type: tokenParamValue, Data: "a"},
			},
			Output: "LOCATION:text\r\n",
		},
	})
}

func TestPropMethod(t *testing.T) {
	testProps[PropMethod](t, []typeProp{
		{ // 1
			Value:  "text",
			Output: "METHOD:text\r\n",
		},
		{ // 2
			Value:  "text;",
			Error:  ErrInvalidText,
			Output: "METHOD:\r\n",
		},
		{ // 3
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "OTHER"},
				{Type: tokenParamValue, Data: "a"},
			},
			Output: "METHOD:text\r\n",
		},
	})
}

func TestPropOrganizer(t *testing.T) {
	testProps[PropOrganizer](t, []typeProp{
		{ // 1
			Value:  "http://example.com",
			Output: "ORGANIZER:http://example.com\r\n",
		},
		{ // 2
			Value:  "http://a%:b@example.com",
			Error:  url.EscapeError("%"),
			Output: "ORGANIZER:http://example.com\r\n",
		},
		{ // 3
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "SENT-BY"},
				{Type: tokenParamQuotedValue, Data: "a"},
			},
			Output: "ORGANIZER;SENT-BY=\"a\":http://example.com\r\n",
		},
		{ // 4
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "SENT-BY"},
				{Type: tokenParamQuotedValue, Data: "a"},
				{Type: tokenParamQuotedValue, Data: "b"},
			},
			Error:  ErrInvalidParam,
			Output: "ORGANIZER:http://example.com\r\n",
		},
		{ // 5
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "SENT-BY"},
				{Type: tokenParamQuotedValue, Data: "a"},
				{Type: tokenParamName, Data: "SENT-BY"},
				{Type: tokenParamQuotedValue, Data: "b"},
			},
			Error:  ErrDuplicateParam,
			Output: "ORGANIZER;SENT-BY=\"a\":http://example.com\r\n",
		},
		{ // 6
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "SENT-BY"},
				{Type: tokenParamValue, Data: "a"},
			},
			Error:  ErrInvalidParam,
			Output: "ORGANIZER:http://example.com\r\n",
		},
		{ // 7
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "CN"},
				{Type: tokenParamValue, Data: "a"},
			},
			Output: "ORGANIZER;CN=a:http://example.com\r\n",
		},
		{ // 8
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "CN"},
				{Type: tokenParamQuotedValue, Data: "a"},
				{Type: tokenParamQuotedValue, Data: "b"},
			},
			Error:  ErrInvalidParam,
			Output: "ORGANIZER:http://example.com\r\n",
		},
		{ // 9
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "CN"},
				{Type: tokenParamQuotedValue, Data: "a"},
				{Type: tokenParamName, Data: "CN"},
				{Type: tokenParamQuotedValue, Data: "b"},
			},
			Error:  ErrDuplicateParam,
			Output: "ORGANIZER;SENT-BY=\"a\":http://example.com\r\n",
		},
		{ // 10
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "DIR"},
				{Type: tokenParamQuotedValue, Data: "a"},
			},
			Output: "ORGANIZER;DIR=\"a\":http://example.com\r\n",
		},
		{ // 11
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "DIR"},
				{Type: tokenParamQuotedValue, Data: "a"},
				{Type: tokenParamQuotedValue, Data: "b"},
			},
			Error:  ErrInvalidParam,
			Output: "ORGANIZER:http://example.com\r\n",
		},
		{ // 12
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "DIR"},
				{Type: tokenParamQuotedValue, Data: "a"},
				{Type: tokenParamName, Data: "DIR"},
				{Type: tokenParamQuotedValue, Data: "b"},
			},
			Error:  ErrDuplicateParam,
			Output: "ORGANIZER;DIR=\"a\":http://example.com\r\n",
		},
		{ // 13
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "DIR"},
				{Type: tokenParamValue, Data: "a"},
			},
			Error:  ErrInvalidParam,
			Output: "ORGANIZER:http://example.com\r\n",
		},
		{ // 14
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "LANGUAGE"},
				{Type: tokenParamValue, Data: "a"},
			},
			Output: "ORGANIZER;LANGUAGE=a:http://example.com\r\n",
		},
		{ // 15
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "LANGUAGE"},
				{Type: tokenParamValue, Data: "a"},
				{Type: tokenParamValue, Data: "b"},
			},
			Error:  ErrInvalidParam,
			Output: "ORGANIZER:http://example.com\r\n",
		},
		{ // 16
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "LANGUAGE"},
				{Type: tokenParamValue, Data: "a"},
				{Type: tokenParamName, Data: "LANGUAGE"},
				{Type: tokenParamValue, Data: "b"},
			},
			Error:  ErrDuplicateParam,
			Output: "ORGANIZER;LANGUAGE=a:http://example.com\r\n",
		},
		{ // 17
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "OTHER"},
				{Type: tokenParamValue, Data: "a"},
			},
			Output: "ORGANIZER:http://example.com\r\n",
		},
	})
}

func TestPropPercentComplete(t *testing.T) {
	testProps[PropPercentComplete](t, []typeProp{
		{ // 1
			Value:  "1",
			Output: "PERCENT-COMPLETE:1\r\n",
		},
		{ // 2
			Value: "x",
			Error: &strconv.NumError{
				Func: "ParseInt",
				Num:  "x",
				Err:  strconv.ErrSyntax,
			},
			Output: "PERCENT-COMPLETE:0\r\n",
		},
		{ // 3
			Value: "1",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "OTHER"},
				{Type: tokenParamValue, Data: "a"},
			},
			Output: "PERCENT-COMPLETE:1\r\n",
		},
	})
}

func TestPropPriority(t *testing.T) {
	testProps[PropPriority](t, []typeProp{
		{ // 1
			Value:  "1",
			Output: "PRIORITY:1\r\n",
		},
		{ // 2
			Value: "x",
			Error: &strconv.NumError{
				Func: "ParseInt",
				Num:  "x",
				Err:  strconv.ErrSyntax,
			},
			Output: "PRIORITY:0\r\n",
		},
		{ // 3
			Value: "1",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "OTHER"},
				{Type: tokenParamValue, Data: "a"},
			},
			Output: "PRIORITY:1\r\n",
		},
	})
}

func TestPropProductID(t *testing.T) {
	testProps[PropProductID](t, []typeProp{
		{ // 1
			Value:  "text",
			Output: "PRODID:text\r\n",
		},
		{ // 2
			Value:  "text;",
			Error:  ErrInvalidText,
			Output: "PRODID:\r\n",
		},
		{ // 3
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "OTHER"},
				{Type: tokenParamValue, Data: "a"},
			},
			Output: "PRODID:text\r\n",
		},
	})
}

func TestPropRecurrenceDateTimes(t *testing.T) {
	testProps[PropRecurrenceDateTimes](t, []typeProp{
		{ // 1
			Value:  "20011225T131415",
			Output: "RDATE:20011225T131415\r\n",
		},
		{ // 2
			Value: "20011240T131415",
			Error: &time.ParseError{
				Layout:  "20060102T150405",
				Value:   "20011240T131415",
				Message: ": day out of range",
			},
			Output: "RDATE:\r\n",
		},
		{ // 3
			Value: "20011225T131415",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "VALUE"},
				{Type: tokenParamValue, Data: "DATE-TIME"},
			},
			Output: "RDATE:20011225T131415\r\n",
		},
		{ // 4
			Value: "20011225T131415",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "VALUE"},
				{Type: tokenParamValue, Data: "DATE-TIME"},
				{Type: tokenParamValue, Data: "DATE"},
			},
			Error:  ErrInvalidValue,
			Output: "RDATE:\r\n",
		},
		{ // 5
			Value: "20011225T131415",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "VALUE"},
				{Type: tokenParamValue, Data: "DATE-TIME"},
				{Type: tokenParamName, Data: "VALUE"},
				{Type: tokenParamValue, Data: "DATE"},
			},
			Error:  ErrDuplicateParam,
			Output: "RDATE:\r\n",
		},
		{ // 6
			Value: "20011225T131415",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "VALUE"},
				{Type: tokenParamValue, Data: "DATE"},
			},
			Error: &time.ParseError{
				Layout:    "20060102",
				Value:     "20011225T131415",
				ValueElem: "T131415",
				Message:   ": extra text: \"T131415\"",
			},
			Output: "RDATE:\r\n",
		},
		{ // 7
			Value: "19970101T180000Z/PT5H30M",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "VALUE"},
				{Type: tokenParamValue, Data: "PERIOD"},
			},
			Output: "RDATE;VALUE=PERIOD:19970101T180000Z/PT5H30M\r\n",
		},
		{ // 8
			Value: "19970101T180000Z",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "VALUE"},
				{Type: tokenParamValue, Data: "PERIOD"},
			},
			Error:  ErrInvalidPeriod,
			Output: "RDATE:\r\n",
		},
		{ // 9
			Value: "20011225",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "VALUE"},
				{Type: tokenParamValue, Data: "DATE"},
			},
			Output: "RDATE;VALUE=DATE:20011225\r\n",
		},
		{ // 10
			Value: "20011225",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "VALUE"},
				{Type: tokenParamValue, Data: "UNKNOWN"},
			},
			Error:  ErrInvalidValue,
			Output: "RDATE:\r\n",
		},
		{ // 11
			Value: "20011225T131415",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "OTHER"},
				{Type: tokenParamValue, Data: "a"},
			},
			Output: "RDATE:20011225T131415\r\n",
		},
	})
}

func TestPropRecurrenceID(t *testing.T) {
	testProps[PropRecurrenceID](t, []typeProp{
		{ // 1
			Value:  "20011225T131415",
			Output: "RECURRENCE-ID:20011225T131415\r\n",
		},
		{ // 2
			Value: "20011240T131415",
			Error: &time.ParseError{
				Layout:  "20060102T150405",
				Value:   "20011240T131415",
				Message: ": day out of range",
			},
			Output: "RECURRENCE-ID:\r\n",
		},
		{ // 3
			Value: "20011225T131415",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "RANGE"},
				{Type: tokenParamValue, Data: "THISANDFUTURE"},
			},
			Output: "RECURRENCE-ID;RANGE=THISANDFUTURE:20011225T131415\r\n",
		},
		{ // 4
			Value: "20011225T131415",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "RANGE"},
				{Type: tokenParamValue, Data: "ANYTHING-ELSE"},
			},
			Error:  ErrInvalidParam,
			Output: "RECURRENCE-ID:\r\n",
		},
		{ // 5
			Value: "20011225T131415",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "RANGE"},
				{Type: tokenParamValue, Data: "THISANDFUTURE"},
				{Type: tokenParamName, Data: "RANGE"},
				{Type: tokenParamValue, Data: "THISANDFUTURE"},
			},
			Error:  ErrDuplicateParam,
			Output: "RECURRENCE-ID:\r\n",
		},
		{ // 6
			Value: "20011225T131415",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "VALUE"},
				{Type: tokenParamValue, Data: "DATE-TIME"},
			},
			Output: "RECURRENCE-ID:20011225T131415\r\n",
		},
		{ // 7
			Value: "20011225T131415",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "VALUE"},
				{Type: tokenParamValue, Data: "DATE-TIME"},
				{Type: tokenParamValue, Data: "DATE"},
			},
			Error:  ErrInvalidValue,
			Output: "RECURRENCE-ID:\r\n",
		},
		{ // 8
			Value: "20011225T131415",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "VALUE"},
				{Type: tokenParamValue, Data: "DATE-TIME"},
				{Type: tokenParamName, Data: "VALUE"},
				{Type: tokenParamValue, Data: "DATE"},
			},
			Error:  ErrDuplicateParam,
			Output: "RECURRENCE-ID:\r\n",
		},
		{ // 9
			Value: "20011225T131415",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "VALUE"},
				{Type: tokenParamValue, Data: "DATE"},
			},
			Error: &time.ParseError{
				Layout:    "20060102",
				Value:     "20011225T131415",
				ValueElem: "T131415",
				Message:   ": extra text: \"T131415\"",
			},
			Output: "RECURRENCE-ID:\r\n",
		},
		{ // 10
			Value: "20011225",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "VALUE"},
				{Type: tokenParamValue, Data: "DATE"},
			},
			Output: "RECURRENCE-ID;VALUE=DATE:20011225\r\n",
		},
		{ // 11
			Value: "20011225",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "VALUE"},
				{Type: tokenParamValue, Data: "UNKNOWN"},
			},
			Error:  ErrInvalidValue,
			Output: "RECURRENCE-ID:\r\n",
		},
		{ // 12
			Value: "20011225T131415",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "OTHER"},
				{Type: tokenParamValue, Data: "a"},
			},
			Output: "RECURRENCE-ID:20011225T131415\r\n",
		},
	})
}

func TestPropRelatedTo(t *testing.T) {
	testProps[PropRelatedTo](t, []typeProp{
		{ // 1
			Value:  "text",
			Output: "RELATED-TO:text\r\n",
		},
		{ // 2
			Value:  "text;",
			Error:  ErrInvalidText,
			Output: "RELATED-TO:\r\n",
		},
		{ // 3
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "RELTYPE"},
				{Type: tokenParamValue, Data: "PARENT"},
			},
			Output: "RELATED-TO;RELTYPE=PARENT:text\r\n",
		},
		{ // 4
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "RELTYPE"},
				{Type: tokenParamValue, Data: "PARENT"},
				{Type: tokenParamValue, Data: "CHILD"},
			},
			Error:  ErrInvalidParam,
			Output: "RELATED-TO:\r\n",
		},
		{ // 5
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "RELTYPE"},
				{Type: tokenParamValue, Data: "PARENT"},
				{Type: tokenParamName, Data: "RELTYPE"},
				{Type: tokenParamValue, Data: "CHILD"},
			},
			Error:  ErrDuplicateParam,
			Output: "RELATED-TO:\r\n",
		},
		{ // 6
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "OTHER"},
				{Type: tokenParamValue, Data: "a"},
			},
			Output: "RELATED-TO:text\r\n",
		},
	})
}

func TestPropRepeat(t *testing.T) {
	testProps[PropRepeat](t, []typeProp{
		{ // 1
			Value:  "1",
			Output: "REPEAT:1\r\n",
		},
		{ // 2
			Value: "x",
			Error: &strconv.NumError{
				Func: "ParseInt",
				Num:  "x",
				Err:  strconv.ErrSyntax,
			},
			Output: "REPEAT:0\r\n",
		},
		{ // 3
			Value: "1",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "OTHER"},
				{Type: tokenParamValue, Data: "a"},
			},
			Output: "REPEAT:1\r\n",
		},
	})
}

func TestPropRequestStatus(t *testing.T) {
	testProps[PropRequestStatus](t, []typeProp{
		{ // 1
			Value:  "text",
			Output: "REQUEST-STATUS:text\r\n",
		},
		{ // 2
			Value:  "text;",
			Error:  ErrInvalidText,
			Output: "REQUEST-STATUS:\r\n",
		},
		{ // 3
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "OTHER"},
				{Type: tokenParamValue, Data: "a"},
			},
			Output: "REQUEST-STATUS:text\r\n",
		},
	})
}

func TestPropResources(t *testing.T) {
	testProps[PropResources](t, []typeProp{
		{ // 1
			Value:  "text",
			Output: "RESOURCES:text\r\n",
		},
		{ // 2
			Value:  "text;",
			Error:  ErrInvalidText,
			Output: "RESOURCES:\r\n",
		},
		{ // 3
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "ALTREP"},
				{Type: tokenParamQuotedValue, Data: "http://example.com"},
			},
			Output: "RESOURCES;ALTREP=\"http://example.com\":text\r\n",
		},
		{ // 4
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "ALTREP"},
				{Type: tokenParamQuotedValue, Data: "http://example.com"},
				{Type: tokenParamQuotedValue, Data: "http://another.com"},
			},
			Error:  ErrInvalidParam,
			Output: "RESOURCES;ALTREP=\"http://example.com\":text\r\n",
		},
		{ // 5
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "ALTREP"},
				{Type: tokenParamQuotedValue, Data: "http://example.com"},
				{Type: tokenParamName, Data: "ALTREP"},
				{Type: tokenParamQuotedValue, Data: "http://another.com"},
			},
			Error:  ErrDuplicateParam,
			Output: "RESOURCES;ALTREP=\"http://example.com\":text\r\n",
		},
		{ // 6
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "ALTREP"},
				{Type: tokenParamValue, Data: "http://example.com"},
			},
			Error:  ErrInvalidParam,
			Output: "RESOURCES:text\r\n",
		},
		{ // 7
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "LANGUAGE"},
				{Type: tokenParamValue, Data: "a"},
			},
			Output: "RESOURCES;LANGUAGE=a:text\r\n",
		},
		{ // 8
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "LANGUAGE"},
				{Type: tokenParamValue, Data: "a"},
				{Type: tokenParamValue, Data: "b"},
			},
			Error:  ErrInvalidParam,
			Output: "RESOURCES:text\r\n",
		},
		{ // 9
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "LANGUAGE"},
				{Type: tokenParamValue, Data: "a"},
				{Type: tokenParamName, Data: "LANGUAGE"},
				{Type: tokenParamValue, Data: "b"},
			},
			Error:  ErrDuplicateParam,
			Output: "RESOURCES;LANGUAGE=a:text\r\n",
		},
		{ // 10
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "OTHER"},
				{Type: tokenParamValue, Data: "a"},
			},
			Output: "RESOURCES:text\r\n",
		},
	})
}

func TestPropRecurrenceRule(t *testing.T) {
	testProps[PropRecurrenceRule](t, []typeProp{
		{ // 1
			Value:  "FREQ=SECONDLY",
			Output: "RRULE:FREQ=SECONDLY\r\n",
		},
		{ // 2
			Value:  "",
			Error:  ErrInvalidRecur,
			Output: "RRULE:\r\n",
		},
		{ // 3
			Value: "FREQ=SECONDLY",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "OTHER"},
				{Type: tokenParamValue, Data: "a"},
			},
			Output: "RRULE:FREQ=SECONDLY\r\n",
		},
	})
}

func TestPropSequence(t *testing.T) {
	testProps[PropSequence](t, []typeProp{
		{ // 1
			Value:  "1",
			Output: "SEQUENCE:1\r\n",
		},
		{ // 2
			Value: "x",
			Error: &strconv.NumError{
				Func: "ParseInt",
				Num:  "x",
				Err:  strconv.ErrSyntax,
			},
			Output: "SEQUENCE:0\r\n",
		},
		{ // 3
			Value: "1",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "OTHER"},
				{Type: tokenParamValue, Data: "a"},
			},
			Output: "SEQUENCE:1\r\n",
		},
	})
}

func TestPropStatus(t *testing.T) {
	testPropOptions[PropStatus](t, "STATUS", "TENTATIVE", "CONFIRMED", "CANCELLED", "NEEDS-ACTION", "COMPLETED", "IN-PROCESS", "DRAFT", "FINAL")
}

func TestPropSummary(t *testing.T) {
	testProps[PropSummary](t, []typeProp{
		{ // 1
			Value:  "text",
			Output: "SUMMARY:text\r\n",
		},
		{ // 2
			Value:  "text;",
			Error:  ErrInvalidText,
			Output: "SUMMARY:\r\n",
		},
		{ // 3
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "ALTREP"},
				{Type: tokenParamQuotedValue, Data: "http://example.com"},
			},
			Output: "SUMMARY;ALTREP=\"http://example.com\":text\r\n",
		},
		{ // 4
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "ALTREP"},
				{Type: tokenParamQuotedValue, Data: "http://example.com"},
				{Type: tokenParamQuotedValue, Data: "http://another.com"},
			},
			Error:  ErrInvalidParam,
			Output: "SUMMARY;ALTREP=\"http://example.com\":text\r\n",
		},
		{ // 5
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "ALTREP"},
				{Type: tokenParamQuotedValue, Data: "http://example.com"},
				{Type: tokenParamName, Data: "ALTREP"},
				{Type: tokenParamQuotedValue, Data: "http://another.com"},
			},
			Error:  ErrDuplicateParam,
			Output: "SUMMARY;ALTREP=\"http://example.com\":text\r\n",
		},
		{ // 6
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "ALTREP"},
				{Type: tokenParamValue, Data: "http://example.com"},
			},
			Error:  ErrInvalidParam,
			Output: "SUMMARY:text\r\n",
		},
		{ // 7
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "LANGUAGE"},
				{Type: tokenParamValue, Data: "a"},
			},
			Output: "SUMMARY;LANGUAGE=a:text\r\n",
		},
		{ // 8
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "LANGUAGE"},
				{Type: tokenParamValue, Data: "a"},
				{Type: tokenParamValue, Data: "b"},
			},
			Error:  ErrInvalidParam,
			Output: "SUMMARY:text\r\n",
		},
		{ // 9
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "LANGUAGE"},
				{Type: tokenParamValue, Data: "a"},
				{Type: tokenParamName, Data: "LANGUAGE"},
				{Type: tokenParamValue, Data: "b"},
			},
			Error:  ErrDuplicateParam,
			Output: "SUMMARY;LANGUAGE=a:text\r\n",
		},
		{ // 10
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "OTHER"},
				{Type: tokenParamValue, Data: "a"},
			},
			Output: "SUMMARY:text\r\n",
		},
	})
}

func TestPropTimeTransparency(t *testing.T) {
	testPropOptions[PropTimeTransparency](t, "TRANSP", "OPAQUE", "TRANSPARENT")
}

func TestPropTrigger(t *testing.T) {
	testProps[PropTrigger](t, []typeProp{
		{ // 1
			Value:  "P1W",
			Output: "TRIGGER:P1W\r\n",
		},
		{ // 2
			Value:  "PT2W3M4S",
			Error:  ErrInvalidDuration,
			Output: "TRIGGER:\r\n",
		},
		{ // 3
			Value: "P1W",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "VALUE"},
				{Type: tokenParamValue, Data: "DURATION"},
			},
			Output: "TRIGGER:P1W\r\n",
		},
		{ // 4
			Value: "20011225T131415",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "VALUE"},
				{Type: tokenParamValue, Data: "DATE-TIME"},
			},
			Output: "TRIGGER;VALUE=DATE-TIME:20011225T131415\r\n",
		},
		{ // 5
			Value: "P1W",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "VALUE"},
				{Type: tokenParamValue, Data: "DATE-TIME"},
				{Type: tokenParamValue, Data: "DURATION"},
			},
			Error:  ErrInvalidValue,
			Output: "TRIGGER:\r\n",
		},
		{ // 6
			Value: "P1W",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "VALUE"},
				{Type: tokenParamValue, Data: "DATE-TIME"},
				{Type: tokenParamName, Data: "VALUE"},
				{Type: tokenParamValue, Data: "DURATION"},
			},
			Error:  ErrDuplicateParam,
			Output: "TRIGGER:\r\n",
		},
		{ // 7
			Value: "20011240T131415",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "VALUE"},
				{Type: tokenParamValue, Data: "DATE-TIME"},
			},
			Error: &time.ParseError{
				Layout:  "20060102T150405",
				Value:   "20011240T131415",
				Message: ": day out of range",
			},
			Output: "TRIGGER:\r\n",
		},
		{ // 8
			Value: "20011225T131415",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "VALUE"},
				{Type: tokenParamValue, Data: "DATE-TIME"},
			},
			Output: "TRIGGER;VALUE=DATE-TIME:20011225T131415\r\n",
		},
		{ // 9
			Value: "P1W",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "VALUE"},
				{Type: tokenParamValue, Data: "UNKNOWN"},
			},
			Error:  ErrInvalidValue,
			Output: "TRIGGER:\r\n",
		},
		{ // 10
			Value: "P1W",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "OTHER"},
				{Type: tokenParamValue, Data: "a"},
			},
			Output: "TRIGGER:P1W\r\n",
		},
	})
}

func TestPropTimezoneID(t *testing.T) {
	testProps[PropTimezoneID](t, []typeProp{
		{ // 1
			Value:  "text",
			Output: "TZID:text\r\n",
		},
		{ // 2
			Value:  "text;",
			Error:  ErrInvalidText,
			Output: "TZID:\r\n",
		},
		{ // 3
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "OTHER"},
				{Type: tokenParamValue, Data: "a"},
			},
			Output: "TZID:text\r\n",
		},
	})
}

func TestPropTimezoneName(t *testing.T) {
	testProps[PropTimezoneName](t, []typeProp{
		{ // 1
			Value:  "text",
			Output: "TZNAME:text\r\n",
		},
		{ // 2
			Value:  "text;",
			Error:  ErrInvalidText,
			Output: "TZNAME:\r\n",
		},
		{ // 3
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "LANGUAGE"},
				{Type: tokenParamValue, Data: "a"},
			},
			Output: "TZNAME;LANGUAGE=a:text\r\n",
		},
		{ // 4
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "LANGUAGE"},
				{Type: tokenParamValue, Data: "a"},
				{Type: tokenParamValue, Data: "b"},
			},
			Error:  ErrInvalidParam,
			Output: "TZNAME:text\r\n",
		},
		{ // 5
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "LANGUAGE"},
				{Type: tokenParamValue, Data: "a"},
				{Type: tokenParamName, Data: "LANGUAGE"},
				{Type: tokenParamValue, Data: "b"},
			},
			Error:  ErrDuplicateParam,
			Output: "TZNAME;LANGUAGE=a:text\r\n",
		},
		{ // 6
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "OTHER"},
				{Type: tokenParamValue, Data: "a"},
			},
			Output: "TZNAME:text\r\n",
		},
	})
}

func TestPropTimezoneOffsetFrom(t *testing.T) {
	testProps[PropTimezoneOffsetFrom](t, []typeProp{
		{ // 1
			Value:  "0100",
			Output: "TZOFFSETFROM:+0100\r\n",
		},
		{ // 2
			Value:  "x",
			Error:  ErrInvalidOffset,
			Output: "TZOFFSETFROM:+0000\r\n",
		},
		{ // 3
			Value: "0200",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "OTHER"},
				{Type: tokenParamValue, Data: "a"},
			},
			Output: "TZOFFSETFROM:+0200\r\n",
		},
	})
}

func TestPropTimezoneOffsetTo(t *testing.T) {
	testProps[PropTimezoneOffsetTo](t, []typeProp{
		{ // 1
			Value:  "0100",
			Output: "TZOFFSETTO:+0100\r\n",
		},
		{ // 2
			Value:  "x",
			Error:  ErrInvalidOffset,
			Output: "TZOFFSETTO:+0000\r\n",
		},
		{ // 3
			Value: "0200",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "OTHER"},
				{Type: tokenParamValue, Data: "a"},
			},
			Output: "TZOFFSETTO:+0200\r\n",
		},
	})
}

func TestPropTimezoneURL(t *testing.T) {
	testProps[PropTimezoneURL](t, []typeProp{
		{ // 1
			Value:  "http://example.com",
			Output: "TZURL:http://example.com\r\n",
		},
		{ // 2
			Value:  "http://a%:b@example.com",
			Error:  url.EscapeError("%"),
			Output: "TZURL:http://example.com\r\n",
		},
		{ // 3
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "OTHER"},
				{Type: tokenParamValue, Data: "a"},
			},
			Output: "TZURL:http://example.com\r\n",
		},
	})
}

func TestPropUID(t *testing.T) {
	testProps[PropUID](t, []typeProp{
		{ // 1
			Value:  "text",
			Output: "UID:text\r\n",
		},
		{ // 2
			Value:  "text;",
			Error:  ErrInvalidText,
			Output: "UID:\r\n",
		},
		{ // 3
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "OTHER"},
				{Type: tokenParamValue, Data: "a"},
			},
			Output: "UID:text\r\n",
		},
	})
}

func TestPropURL(t *testing.T) {
	testProps[PropURL](t, []typeProp{
		{ // 1
			Value:  "http://example.com",
			Output: "URL:http://example.com\r\n",
		},
		{ // 2
			Value:  "http://a%:b@example.com",
			Error:  url.EscapeError("%"),
			Output: "URL:http://example.com\r\n",
		},
		{ // 3
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "OTHER"},
				{Type: tokenParamValue, Data: "a"},
			},
			Output: "URL:http://example.com\r\n",
		},
	})
}

func TestPropURI(t *testing.T) {
	testProps[PropURI](t, []typeProp{
		{ // 1
			Value:  "http://example.com",
			Output: "URI:http://example.com\r\n",
		},
		{ // 2
			Value:  "http://a%:b@example.com",
			Error:  url.EscapeError("%"),
			Output: "URI:http://example.com\r\n",
		},
		{ // 3
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "OTHER"},
				{Type: tokenParamValue, Data: "a"},
			},
			Output: "URI:http://example.com\r\n",
		},
	})
}

func TestPropVersion(t *testing.T) {
	testProps[PropVersion](t, []typeProp{
		{ // 1
			Value:  "text",
			Output: "VERSION:text\r\n",
		},
		{ // 2
			Value:  "text;",
			Error:  ErrInvalidText,
			Output: "VERSION:\r\n",
		},
		{ // 3
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "OTHER"},
				{Type: tokenParamValue, Data: "a"},
			},
			Output: "VERSION:text\r\n",
		},
	})
}

func TestPropAlarmAgent(t *testing.T) {
	testProps[PropAlarmAgent](t, []typeProp{
		{ // 1
			Value:  "text",
			Output: "ALARM-AGENT:text\r\n",
		},
		{ // 2
			Value:  "text;",
			Error:  ErrInvalidText,
			Output: "ALARM-AGENT:\r\n",
		},
		{ // 3
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "URI"},
				{Type: tokenParamQuotedValue, Data: "http://example.com"},
			},
			Output: "ALARM-AGENT;URI=\"http://example.com\":text\r\n",
		},
		{ // 4
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "URI"},
				{Type: tokenParamValue, Data: "http://example.com"},
			},
			Error:  ErrInvalidParam,
			Output: "ALARM-AGENT:\r\n",
		},
		{ // 5
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "URI"},
				{Type: tokenParamQuotedValue, Data: "http://example.com"},
				{Type: tokenParamName, Data: "URI"},
				{Type: tokenParamQuotedValue, Data: "http://another.com"},
			},
			Error:  ErrDuplicateParam,
			Output: "ALARM-AGENT;URI=\"http://example.com\":text\r\n",
		},
		{ // 6
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "ID"},
				{Type: tokenParamQuotedValue, Data: "myID"},
			},
			Output: "ALARM-AGENT;ID=\"myID\":text\r\n",
		},
		{ // 7
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "ID"},
				{Type: tokenParamValue, Data: "myID"},
			},
			Error:  ErrInvalidParam,
			Output: "ALARM-AGENT:\r\n",
		},
		{ // 8
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "ID"},
				{Type: tokenParamQuotedValue, Data: "myID"},
				{Type: tokenParamName, Data: "ID"},
				{Type: tokenParamQuotedValue, Data: "myID"},
			},
			Error:  ErrDuplicateParam,
			Output: "ALARM-AGENT;ID=\"myID\":text\r\n",
		},
		{ // 9
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "AGENT-ID"},
				{Type: tokenParamQuotedValue, Data: "myID"},
			},
			Output: "ALARM-AGENT;AGENT-ID=\"myID\":text\r\n",
		},
		{ // 10
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "AGENT-ID"},
				{Type: tokenParamValue, Data: "myID"},
			},
			Error:  ErrInvalidParam,
			Output: "ALARM-AGENT:\r\n",
		},
		{ // 11
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "AGENT-ID"},
				{Type: tokenParamQuotedValue, Data: "myID"},
				{Type: tokenParamName, Data: "AGENT-ID"},
				{Type: tokenParamQuotedValue, Data: "myID"},
			},
			Error:  ErrDuplicateParam,
			Output: "ALARM-AGENT;AGENT-ID=\"myID\":text\r\n",
		},
		{ // 12
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "OTHER"},
				{Type: tokenParamValue, Data: "a"},
			},
			Output: "ALARM-AGENT:text\r\n",
		},
	})
}

func TestPropAlarmStatus(t *testing.T) {
	testPropOptions[PropAlarmStatus](t, "STATUS", "ACTIVE", "CANCELLED", "COMPLETED")
}

func TestPropLastTriggered(t *testing.T) {
	testProps[PropLastTriggered](t, []typeProp{
		{ // 1
			Value:  "20011225T131415",
			Output: "LAST-TRIGGERED:20011225T131415\r\n",
		},
		{ // 2
			Value: "20011240T131415",
			Error: &time.ParseError{
				Layout:  "20060102T150405",
				Value:   "20011240T131415",
				Message: ": day out of range",
			},
			Output: "LAST-TRIGGERED:\r\n",
		},
		{ // 3
			Value: "20011225T131415",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "OTHER"},
				{Type: tokenParamValue, Data: "a"},
			},
			Output: "LAST-TRIGGERED:20011225T131415\r\n",
		},
	})
}

func TestPropAcknowledged(t *testing.T) {
	testProps[PropAcknowledged](t, []typeProp{
		{ // 1
			Value:  "20011225T131415",
			Output: "ACKNOWLEDGED:20011225T131415\r\n",
		},
		{ // 2
			Value: "20011240T131415",
			Error: &time.ParseError{
				Layout:  "20060102T150405",
				Value:   "20011240T131415",
				Message: ": day out of range",
			},
			Output: "ACKNOWLEDGED:\r\n",
		},
		{ // 3
			Value: "20011225T131415",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "OTHER"},
				{Type: tokenParamValue, Data: "a"},
			},
			Output: "ACKNOWLEDGED:20011225T131415\r\n",
		},
	})
}

func TestPropProximity(t *testing.T) {
	testProps[PropProximity](t, []typeProp{
		{ // 1
			Value:  "text",
			Output: "PROXIMITY:text\r\n",
		},
		{ // 2
			Value:  "text;",
			Error:  ErrInvalidText,
			Output: "PROXIMITY:\r\n",
		},
		{ // 3
			Value: "text",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "OTHER"},
				{Type: tokenParamValue, Data: "a"},
			},
			Output: "PROXIMITY:text\r\n",
		},
	})
}

func TestPropGeoLocation(t *testing.T) {
	testProps[PropGeoLocation](t, []typeProp{
		{ // 1
			Value:  "http://example.com",
			Output: "GEO-LOCATION:http://example.com\r\n",
		},
		{ // 2
			Value:  "http://a%:b@example.com",
			Error:  url.EscapeError("%"),
			Output: "GEO-LOCATION:http://example.com\r\n",
		},
		{ // 3
			Value: "http://example.com",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "OTHER"},
				{Type: tokenParamValue, Data: "a"},
			},
			Output: "GEO-LOCATION:http://example.com\r\n",
		},
	})
}

func TestPropDefaultAlarm(t *testing.T) {
	testProps[PropDefaultAlarm](t, []typeProp{
		{ // 1
			Value:  "TRUE",
			Output: "DEFAULT-ALARM:TRUE\r\n",
		},
		{ // 2
			Value:  "UNKNOWN",
			Error:  ErrInvalidBoolean,
			Output: "DEFAULT-ALARM:\r\n",
		},
		{ // 3
			Value: "FALSE",
			Params: []parser.Token{
				{Type: tokenParamName, Data: "OTHER"},
				{Type: tokenParamValue, Data: "a"},
			},
			Output: "DEFAULT-ALARM:FALSE\r\n",
		},
	})
}
