package ics

import (
	"bytes"
	"encoding/base64"
	"errors"
	"net/url"
	"reflect"
	"strconv"
	"testing"
	"time"
)

type typeTest struct {
	Params map[string]string
	Data   string
	Input  interface {
		decode(map[string]string, string) error
	}
	Match interface {
		encode(writer)
		valid() error
	}
	Output string
	Error  error
}

var emptyMap = make(map[string]string)

func testType(t *testing.T, tests []typeTest) {
	var buf bytes.Buffer

	for n, test := range tests {
		if test.Params == nil {
			test.Params = emptyMap
		}

		if err := test.Input.decode(test.Params, test.Data); !errors.Is(err, test.Error) {
			if errv := reflect.New(reflect.TypeOf(test.Error)); !errors.As(err, errv.Interface()) || !reflect.DeepEqual(test.Error, errv.Elem().Interface().(error)) {
				t.Errorf("test %d: expecting error %#v, got %#v", n+1, test.Error, errv.Elem().Interface())

				continue
			}
		}

		if test.Error == nil {
			if !reflect.DeepEqual(test.Input, test.Match) {
				t.Errorf("test %d: input does not match expected", n+1)

				continue
			}

			if err := test.Match.valid(); err != nil {
				t.Errorf("test %d: unexpected validation error: %s", n+1, err)

				continue
			}

			test.Match.encode(&buf)

			if str := buf.String(); str != test.Output {
				t.Errorf("test %d: expecting output string %q, got %q", n+1, test.Output, str)
			}

			buf.Reset()
		}
	}
}

func TestBinary(t *testing.T) {
	testType(t, []typeTest{
		{ // 1
			Input: &Binary{},
			Match: &Binary{},
			Error: ErrInvalidEncoding,
		},
		{ // 2
			Params: map[string]string{"ENCODING": "BASE64"},
			Data:   "MTIzNDU=",
			Input:  &Binary{},
			Match:  &Binary{'1', '2', '3', '4', '5'},
			Output: "MTIzNDU=",
		},
		{ // 3
			Params: map[string]string{"ENCODING": "BASE64"},
			Data:   "MTIzNDU",
			Error:  base64.CorruptInputError(4),
			Input:  &Binary{},
		},
	})
}

func TestBoolean(t *testing.T) {
	tr := new(Boolean)
	fa := new(Boolean)
	*tr = true

	testType(t, []typeTest{
		{ // 1
			Data:   "False",
			Input:  fa,
			Match:  fa,
			Output: "FALSE",
		},
		{ // 2
			Data:   "true",
			Input:  tr,
			Match:  tr,
			Output: "TRUE",
		},
		{ // 3
			Data:  "HotDog",
			Input: fa,
			Error: ErrInvalidBoolean,
		},
	})
}

func TestCalendarAddress(t *testing.T) {
	u, _ := url.Parse("http://addr")

	testType(t, []typeTest{
		{ // 1
			Input: &CalendarAddress{},
			Match: &CalendarAddress{},
		},
		{ // 2
			Data:  "http://a%@b",
			Input: &CalendarAddress{},
			Error: url.EscapeError("%"),
		},
		{ // 3
			Data:   "http://addr",
			Input:  &CalendarAddress{*u},
			Match:  &CalendarAddress{*u},
			Output: "http://addr",
		},
	})
}

func TestDate(t *testing.T) {
	testType(t, []typeTest{
		{ // 1
			Data:   "20011225",
			Input:  &Date{},
			Match:  &Date{time.Date(2001, 12, 25, 0, 0, 0, 0, time.UTC)},
			Output: "20011225",
		},
		{ // 2
			Data:   "20081111",
			Input:  &Date{},
			Match:  &Date{time.Date(2008, 11, 11, 0, 0, 0, 0, time.UTC)},
			Output: "20081111",
		},
	})
}

func TestDateTime(t *testing.T) {
	l, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Errorf("unexpected error: %s", err)

		return
	}

	_, errLocation := time.LoadLocation(".")

	testType(t, []typeTest{
		{ // 1
			Data:   "20011225T131415",
			Input:  &DateTime{},
			Match:  &DateTime{time.Date(2001, 12, 25, 13, 14, 15, 0, time.Local)},
			Output: "20011225T131415",
		},
		{ // 2
			Data:   "20011225T131415Z",
			Input:  &DateTime{},
			Match:  &DateTime{time.Date(2001, 12, 25, 13, 14, 15, 0, time.UTC)},
			Output: "20011225T131415Z",
		},
		{ // 3
			Params: map[string]string{"TZID": "America/New_York"},
			Data:   "20011225T131415",
			Input:  &DateTime{},
			Match:  &DateTime{time.Date(2001, 12, 25, 13, 14, 15, 0, l)},
			Output: "20011225T131415",
		},
		{ // 4
			Params: map[string]string{"TZID": "."},
			Data:   "20011225T131415",
			Input:  &DateTime{},
			Error:  errLocation,
		},
		{ // 5
			Params: map[string]string{"TZID": "America/New_York"},
			Data:   "20011240T131415",
			Input:  &DateTime{},
			Error: &time.ParseError{
				Layout:  "20060102T150405",
				Value:   "20011240T131415",
				Message: ": day out of range",
			},
		},
		{ // 6
			Data:  "20011240T131415",
			Input: &DateTime{},
			Error: &time.ParseError{
				Layout:  "20060102T150405",
				Value:   "20011240T131415",
				Message: ": day out of range",
			},
		},
		{ // 7
			Data:  "20011240T131415Z",
			Input: &DateTime{},
			Error: &time.ParseError{
				Layout:  "20060102T150405Z",
				Value:   "20011240T131415Z",
				Message: ": day out of range",
			},
		},
	})
}

func TestDuration(t *testing.T) {
	testType(t, []typeTest{
		{ // 1
			Data:   "P1W",
			Input:  &Duration{},
			Match:  &Duration{Weeks: 1},
			Output: "P1W",
		},
		{ // 2
			Data:   "P1D",
			Input:  &Duration{},
			Match:  &Duration{Days: 1},
			Output: "P1D",
		},
		{ // 3
			Data:   "PT1H",
			Input:  &Duration{},
			Match:  &Duration{Hours: 1},
			Output: "PT1H",
		},
		{ // 4
			Data:   "PT1M",
			Input:  &Duration{},
			Match:  &Duration{Minutes: 1},
			Output: "PT1M",
		},
		{ // 5
			Data:   "PT1S",
			Input:  &Duration{},
			Match:  &Duration{Seconds: 1},
			Output: "PT1S",
		},
		{ // 6
			Data:   "P25W",
			Input:  &Duration{},
			Match:  &Duration{Weeks: 25},
			Output: "P25W",
		},
		{ // 7
			Data:  "P25W1D",
			Input: &Duration{},
			Error: ErrInvalidDuration,
		},
		{ // 8
			Data:  "P25G",
			Input: &Duration{},
			Error: ErrInvalidDuration,
		},
		{ // 9
			Data:   "P1DT2H3M4S",
			Input:  &Duration{},
			Match:  &Duration{Days: 1, Hours: 2, Minutes: 3, Seconds: 4},
			Output: "P1DT2H3M4S",
		},
		{ // 10
			Data:   "PT0S",
			Input:  &Duration{},
			Match:  &Duration{},
			Output: "PT0S",
		},
		{ // 11
			Data:   "+P1DT2H3M4S",
			Input:  &Duration{},
			Match:  &Duration{Days: 1, Hours: 2, Minutes: 3, Seconds: 4},
			Output: "P1DT2H3M4S",
		},
		{ // 12
			Data:   "-P1DT2H3M4S",
			Input:  &Duration{},
			Match:  &Duration{Negative: true, Days: 1, Hours: 2, Minutes: 3, Seconds: 4},
			Output: "-P1DT2H3M4S",
		},
		{ // 13
			Data:  "1DT2H3M4S",
			Input: &Duration{},
			Error: ErrInvalidDuration,
		},
		{ // 14
			Data:  "PT2W3M4S",
			Input: &Duration{},
			Error: ErrInvalidDuration,
		},
		{ // 15
			Data:  "PT2D3M4S",
			Input: &Duration{},
			Error: ErrInvalidDuration,
		},
		{ // 16
			Data:  "PT1M2H3M",
			Input: &Duration{},
			Error: ErrInvalidDuration,
		},
		{ // 17
			Data:  "PT1M3M",
			Input: &Duration{},
			Error: ErrInvalidDuration,
		},
		{ // 18
			Data:  "PT1S3S",
			Input: &Duration{},
			Error: ErrInvalidDuration,
		},
		{ // 19
			Data:  "P",
			Input: &Duration{},
			Error: ErrInvalidDuration,
		},
		{ // 20
			Data:  "P18446744073709551616W",
			Input: &Duration{},
			Error: &strconv.NumError{
				Func: "ParseUint",
				Num:  "18446744073709551616",
				Err:  strconv.ErrRange,
			},
		},
		{ // 21
			Data:   "PT3M4S",
			Input:  &Duration{},
			Match:  &Duration{Minutes: 3, Seconds: 4},
			Output: "PT3M4S",
		},
	})
}

func TestFloat(t *testing.T) {
	f := Float(1)

	testType(t, []typeTest{
		{ // 1
			Data:   "1",
			Input:  new(Float),
			Match:  &f,
			Output: "1",
		},
		{ // 2
			Data:  "z",
			Input: new(Float),
			Error: &strconv.NumError{
				Func: "ParseFloat",
				Num:  "z",
				Err:  strconv.ErrSyntax,
			},
		},
	})
}

func TestTFloat(t *testing.T) {
	testType(t, []typeTest{
		{ // 1
			Data:   "1;2",
			Input:  new(TFloat),
			Match:  &TFloat{1, 2},
			Output: "1;2",
		},
		{ // 2
			Data:  "1",
			Input: new(TFloat),
			Error: ErrInvalidTFloat,
		},
		{ // 3
			Data:  "z;1",
			Input: new(Float),
			Error: &strconv.NumError{
				Func: "ParseFloat",
				Num:  "z;1",
				Err:  strconv.ErrSyntax,
			},
		},
		{ // 4
			Data:  "1;y",
			Input: new(Float),
			Error: &strconv.NumError{
				Func: "ParseFloat",
				Num:  "1;y",
				Err:  strconv.ErrSyntax,
			},
		},
	})
}

func TestInteger(t *testing.T) {
	i := Integer(1)

	testType(t, []typeTest{
		{ // 1
			Data:   "1",
			Input:  new(Integer),
			Match:  &i,
			Output: "1",
		},
		{ // 2
			Data:  "x",
			Input: new(Integer),
			Error: &strconv.NumError{
				Func: "ParseInt",
				Num:  "x",
				Err:  strconv.ErrSyntax,
			},
		},
	})
}

func TestPeriod(t *testing.T) {
	testType(t, []typeTest{
		{ // 1
			Data:  "19970101T180000Z/19970102T070000Z",
			Input: &Period{},
			Match: &Period{
				Start: DateTime{Time: time.Date(1997, 1, 1, 18, 0, 0, 0, time.UTC)},
				End:   DateTime{Time: time.Date(1997, 1, 2, 7, 0, 0, 0, time.UTC)},
			},
			Output: "19970101T180000Z/19970102T070000Z",
		},
		{ // 2
			Data:  "19970101T180000Z/PT5H30M",
			Input: &Period{},
			Match: &Period{
				Start:    DateTime{Time: time.Date(1997, 1, 1, 18, 0, 0, 0, time.UTC)},
				Duration: Duration{Hours: 5, Minutes: 30},
			},
			Output: "19970101T180000Z/PT5H30M",
		},
		{ // 3
			Data:  "19970101T180000Z",
			Input: &Period{},
			Error: ErrInvalidPeriod,
		},
		{ // 4
			Data:  "19970101T180000Z/",
			Input: &Period{},
			Error: ErrInvalidPeriod,
		},
		{ // 5
			Data:  "20011240T131415/PT2W3M4S",
			Input: &Period{},
			Error: &time.ParseError{
				Layout:  "20060102T150405",
				Value:   "20011240T131415",
				Message: ": day out of range",
			},
		},
		{ // 6
			Data:  "19970101T180000/PH30M",
			Input: &Period{},
			Error: strconv.ErrSyntax,
		},
		{ // 7
			Data:  "19970101T180000Z/19970132T070000Z",
			Input: &Period{},
			Error: &time.ParseError{
				Layout:  "20060102T150405Z",
				Value:   "19970132T070000Z",
				Message: ": day out of range",
			},
		},
	})
}

func TestRecur(t *testing.T) {
	testType(t, []typeTest{
		{ // 1
			Data:   "FREQ=SECONDLY",
			Input:  &Recur{},
			Match:  &Recur{},
			Output: "FREQ=SECONDLY",
		},
		{ // 2
			Data:  "FREQ=MINUTELY",
			Input: &Recur{},
			Match: &Recur{
				Frequency: Minutely,
			},
			Output: "FREQ=MINUTELY",
		},
		{ // 3
			Data:  "FREQ=HOURLY;COUNT=10",
			Input: &Recur{},
			Match: &Recur{
				Frequency: Hourly,
				Count:     10,
			},
			Output: "FREQ=HOURLY;COUNT=10",
		},
		{ // 4
			Data:  "FREQ=DAILY;UNTIL=20011125",
			Input: &Recur{},
			Match: &Recur{
				Frequency: Daily,
				Until:     time.Date(2001, 11, 25, 0, 0, 0, 0, time.UTC),
			},
			Output: "FREQ=DAILY;UNTIL=20011125",
		},
		{ // 5
			Data:  "FREQ=WEEKLY;UNTIL=20011125T131415",
			Input: &Recur{},
			Match: &Recur{
				Frequency: Weekly,
				Until:     time.Date(2001, 11, 25, 13, 14, 15, 0, time.Local),
				UntilTime: true,
			},
			Output: "FREQ=WEEKLY;UNTIL=20011125T131415",
		},
		{ // 6
			Data:  "UNTIL=20011125;FREQ=MONTHLY",
			Input: &Recur{},
			Match: &Recur{
				Frequency: Monthly,
				Until:     time.Date(2001, 11, 25, 0, 0, 0, 0, time.UTC),
			},
			Output: "FREQ=MONTHLY;UNTIL=20011125",
		},
		{ // 7
			Data:  "FREQ=YEARLY;UNTIL=20011125T131415Z",
			Input: &Recur{},
			Match: &Recur{
				Frequency: Yearly,
				Until:     time.Date(2001, 11, 25, 13, 14, 15, 0, time.UTC),
				UntilTime: true,
			},
			Output: "FREQ=YEARLY;UNTIL=20011125T131415Z",
		},
		{ // 8
			Data:  "FREQ=UNKNOWN",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 9
			Data:  "FREQ=SECONDLY;COUNT=-1",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 10
			Data:  "FREQ=SECONDLY;UNTIL=ABC",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 11
			Data:  "FREQ=SECONDLY;INTERVAL=10",
			Input: &Recur{},
			Match: &Recur{
				Interval: 10,
			},
			Output: "FREQ=SECONDLY;INTERVAL=10",
		},
		{ // 12
			Data:  "FREQ=SECONDLY;BYSECOND=1,2,60",
			Input: &Recur{},
			Match: &Recur{
				BySecond: []uint8{1, 2, 60},
			},
			Output: "FREQ=SECONDLY;BYSECOND=1,2,60",
		},
		{ // 13
			Data:  "FREQ=SECONDLY;BYSECOND=1,2,61",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 14
			Data:  "FREQ=SECONDLY;BYSECOND=1,2,-1",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 15
			Data:  "FREQ=SECONDLY;BYSECOND=1,2,A",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 16
			Data:  "FREQ=SECONDLY;BYMINUTE=1,2,59",
			Input: &Recur{},
			Match: &Recur{
				ByMinute: []uint8{1, 2, 59},
			},
			Output: "FREQ=SECONDLY;BYMINUTE=1,2,59",
		},
		{ // 17
			Data:  "FREQ=SECONDLY;BYMINUTE=1,2,60",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 18
			Data:  "FREQ=SECONDLY;BYMINUTE=1,2,-1",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 19
			Data:  "FREQ=SECONDLY;BYMINUTE=1,2,A",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 20
			Data:  "FREQ=SECONDLY;BYHOUR=1,2,23",
			Input: &Recur{},
			Match: &Recur{
				ByHour: []uint8{1, 2, 23},
			},
			Output: "FREQ=SECONDLY;BYHOUR=1,2,23",
		},
		{ // 21
			Data:  "FREQ=SECONDLY;BYHOUR=1,2,24",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 22
			Data:  "FREQ=SECONDLY;BYHOUR=1,2,-1",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 23
			Data:  "FREQ=SECONDLY;BYHOUR=1,2,A",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 24
			Data:  "FREQ=SECONDLY;BYDAY=WE,+2FR,53MO,-53SU,-9TU,-7TH",
			Input: &Recur{},
			Match: &Recur{
				ByDay: []DayRecur{
					{Day: Wednesday},
					{Day: Friday, Occurrence: 2},
					{Day: Monday, Occurrence: 53},
					{Day: Sunday, Occurrence: -53},
					{Day: Tuesday, Occurrence: -9},
					{Day: Thursday, Occurrence: -7},
				},
			},
			Output: "FREQ=SECONDLY;BYDAY=WE,2FR,53MO,-53SU,-9TU,-7TH",
		},
		{ // 25
			Data:  "FREQ=SECONDLY;BYDAY=UN",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 26
			Data:  "FREQ=SECONDLY;BYDAY=-54MO",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 27
			Data:  "FREQ=SECONDLY;BYDAY=54MO",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 28
			Data:  "FREQ=SECONDLY;BYDAY=MON",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 29
			Data:  "FREQ=SECONDLY;BYDAY=MO,",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 30
			Data:  "FREQ=SECONDLY;BYMONTHDAY=1,31,-1,-31",
			Input: &Recur{},
			Match: &Recur{
				ByMonthDay: []int8{1, 31, -1, -31},
			},
			Output: "FREQ=SECONDLY;BYMONTHDAY=1,31,-1,-31",
		},
		{ // 31
			Data:  "FREQ=SECONDLY;BYMONTHDAY=32",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 32
			Data:  "FREQ=SECONDLY;BYMONTHDAY=-32",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 33
			Data:  "FREQ=SECONDLY;BYMONTHDAY=0",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 34
			Data:  "FREQ=SECONDLY;BYMONTHDAY=A",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 35
			Data:  "FREQ=SECONDLY;BYMONTHDAY=1,",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 36
			Data:  "FREQ=SECONDLY;BYYEARDAY=1,366,-1,-366",
			Input: &Recur{},
			Match: &Recur{
				ByYearDay: []int16{1, 366, -1, -366},
			},
			Output: "FREQ=SECONDLY;BYYEARDAY=1,366,-1,-366",
		},
		{ // 37
			Data:  "FREQ=SECONDLY;BYYEARDAY=0",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 38
			Data:  "FREQ=SECONDLY;BYYEARDAY=367",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 39
			Data:  "FREQ=SECONDLY;BYYEARDAY=-367",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 40
			Data:  "FREQ=SECONDLY;BYYEARDAY=1,",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 41
			Data:  "FREQ=SECONDLY;BYYEARDAY=A",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 42
			Data:  "FREQ=SECONDLY;BYWEEKNO=1,52,-1,-52",
			Input: &Recur{},
			Match: &Recur{
				ByWeekNum: []int8{1, 52, -1, -52},
			},
			Output: "FREQ=SECONDLY;BYWEEKNO=1,52,-1,-52",
		},
		{ // 43
			Data:  "FREQ=SECONDLY;BYYWEEKNO=1,0",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 44
			Data:  "FREQ=SECONDLY;BYYWEEKNO=54",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 45
			Data:  "FREQ=SECONDLY;BYYWEEKNO=-54",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 46
			Data:  "FREQ=SECONDLY;BYYWEEKNO=A",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 47
			Data:  "FREQ=SECONDLY;BYMONTH=1,2,12",
			Input: &Recur{},
			Match: &Recur{
				ByMonth: []Month{January, February, December},
			},
			Output: "FREQ=SECONDLY;BYMONTH=1,2,12",
		},
		{ // 48
			Data:  "FREQ=SECONDLY;BYMONTH=1,2,13",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 49
			Data:  "FREQ=SECONDLY;BYMONTH=1,2,-1",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 50
			Data:  "FREQ=SECONDLY;BYMONTH=1,2,A",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 51
			Data:  "FREQ=SECONDLY;BYSETPOS=1,366,-1,-366",
			Input: &Recur{},
			Match: &Recur{
				BySetPos: []int16{1, 366, -1, -366},
			},
			Output: "FREQ=SECONDLY;BYSETPOS=1,366,-1,-366",
		},
		{ // 52
			Data:  "FREQ=SECONDLY;BYSETPOS=0",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 53
			Data:  "FREQ=SECONDLY;BYSETPOS=367",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 54
			Data:  "FREQ=SECONDLY;BYSETPOS=-367",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 55
			Data:  "FREQ=SECONDLY;BYSETPOS=1,",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 56
			Data:  "FREQ=SECONDLY;BYSETPOS=A",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 57
			Data:  "FREQ=SECONDLY;WKST=SU",
			Input: &Recur{},
			Match: &Recur{
				WeekStart: Sunday,
			},
			Output: "FREQ=SECONDLY;WKST=SU",
		},
		{ // 58
			Data:  "FREQ=SECONDLY;WKST=MO",
			Input: &Recur{},
			Match: &Recur{
				WeekStart: Monday,
			},
			Output: "FREQ=SECONDLY;WKST=MO",
		},
		{ // 59
			Data:  "FREQ=SECONDLY;WKST=TU",
			Input: &Recur{},
			Match: &Recur{
				WeekStart: Tuesday,
			},
			Output: "FREQ=SECONDLY;WKST=TU",
		},
		{ // 60
			Data:  "FREQ=SECONDLY;WKST=WE",
			Input: &Recur{},
			Match: &Recur{
				WeekStart: Wednesday,
			},
			Output: "FREQ=SECONDLY;WKST=WE",
		},
		{ // 61
			Data:  "FREQ=SECONDLY;WKST=TH",
			Input: &Recur{},
			Match: &Recur{
				WeekStart: Thursday,
			},
			Output: "FREQ=SECONDLY;WKST=TH",
		},
		{ // 62
			Data:  "FREQ=SECONDLY;WKST=FR",
			Input: &Recur{},
			Match: &Recur{
				WeekStart: Friday,
			},
			Output: "FREQ=SECONDLY;WKST=FR",
		},
		{ // 63
			Data:  "FREQ=SECONDLY;WKST=SA",
			Input: &Recur{},
			Match: &Recur{
				WeekStart: Saturday,
			},
			Output: "FREQ=SECONDLY;WKST=SA",
		},
		{ // 64
			Data:  "FREQ=SECONDLY;WKST=UN",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 65
			Data:  "FREQ=SECONDLY;",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 66
			Data:  "FREQ=SECONDLY;UNKNOWN=1",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 67
			Data:  "FREQ=SECONDLY;UNKNOWN",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 68
			Data:  "FREQ=HOURLY;COUNT=10;UNTIL=20011125",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 69
			Data:  "FREQ=WEEKLY;UNTIL=20011125A131415",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 70
			Data:  "FREQ=HOURLY;UNTIL=20011125;COUNT=10",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 71
			Data:  "FREQ=SECONDLY;INTERVAL=10;INTERVAL=11",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 72
			Data:  "FREQ=SECONDLY;INTERVAL=a",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 73
			Data:  "FREQ=SECONDLY;BYSECOND=1;BYSECOND=2",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 74
			Data:  "FREQ=SECONDLY;BYMINUTE=1;BYMINUTE=2",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 75
			Data:  "FREQ=SECONDLY;BYHOUR=1;BYHOUR=2",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 76
			Data:  "FREQ=SECONDLY;BYDAY=TH;BYDAY=SA",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 77
			Data:  "FREQ=SECONDLY;BYDAY=-A",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 78
			Data:  "FREQ=SECONDLY;BYDAY=SA",
			Input: &Recur{},
			Match: &Recur{
				ByDay: []DayRecur{
					{Day: Saturday},
				},
			},
			Output: "FREQ=SECONDLY;BYDAY=SA",
		},
		{ // 79
			Data:  "FREQ=SECONDLY;BYMONTHDAY=1;BYMONTHDAY=2",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 80
			Data:  "FREQ=SECONDLY;BYYEARDAY=1;BYYEARDAY=2",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 81
			Data:  "FREQ=SECONDLY;BYWEEKNO=1;BYWEEKNO=2",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 82
			Data:  "FREQ=SECONDLY;BYWEEKNO=A",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 83
			Data:  "FREQ=SECONDLY;BYMONTH=1;BYMONTH=2",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 84
			Data:  "FREQ=SECONDLY;BYSETPOS=1;BYSETPOS=2",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 85
			Data:  "FREQ=SECONDLY;WKST=SU;WKST=MO",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
		{ // 86
			Data:  "WKST=SU",
			Input: &Recur{},
			Error: ErrInvalidRecur,
		},
	})
}

func TestText(t *testing.T) {
	newText := func(s string) *Text {
		nt := Text(s)

		return &nt
	}

	testType(t, []typeTest{
		{ // 1
			Data:   "",
			Input:  new(Text),
			Match:  newText(""),
			Output: "",
		},
		{ // 2
			Data:   "Jackdaws love my big Sphinx of quartz",
			Input:  new(Text),
			Match:  newText("Jackdaws love my big Sphinx of quartz"),
			Output: "Jackdaws love my big Sphinx of quartz",
		},
		{ // 3
			Data:   "Project XYZ Final Review\\nConference Room - 3B\\nCome Prepared.",
			Input:  new(Text),
			Match:  newText("Project XYZ Final Review\nConference Room - 3B\nCome Prepared."),
			Output: "Project XYZ Final Review\\nConference Room - 3B\\nCome Prepared.",
		},
		{ // 4
			Data:   "\\\\\\;\\,\\N\\n",
			Input:  new(Text),
			Match:  newText("\\;,\n\n"),
			Output: "\\\\\\;\\,\\n\\n",
		},
		{ // 5
			Data:  ";",
			Input: new(Text),
			Error: ErrInvalidText,
		},
		{ // 6
			Data:  ",",
			Input: new(Text),
			Error: ErrInvalidText,
		},
		{ // 7
			Data:   "\\x",
			Input:  new(Text),
			Match:  newText("\\x"),
			Output: "\\\\x",
		},
	})
}

func TestMText(t *testing.T) {
	newMText := func(s ...Text) *MText {
		nt := MText(s)

		return &nt
	}

	testType(t, []typeTest{
		{ // 1
			Data:   "",
			Input:  new(MText),
			Match:  newMText(""),
			Output: "",
		},
		{ // 2
			Data:   "a",
			Input:  new(MText),
			Match:  newMText("a"),
			Output: "a",
		},
		{ // 3
			Data:   "a,b",
			Input:  new(MText),
			Match:  newMText("a", "b"),
			Output: "a,b",
		},
		{ // 4
			Data:  "a;b",
			Input: new(MText),
			Error: ErrInvalidText,
		},
	})
}

func TestTime(t *testing.T) {
	l, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Errorf("unexpected error: %s", err)
		return
	}

	_, errLocation := time.LoadLocation(".")

	testType(t, []typeTest{
		{ // 1
			Data:   "010203",
			Input:  &Time{},
			Match:  &Time{Time: time.Date(0, 1, 1, 1, 2, 3, 0, time.Local)},
			Output: "010203",
		},
		{ // 2
			Data:   "010203Z",
			Input:  &Time{},
			Match:  &Time{Time: time.Date(0, 1, 1, 1, 2, 3, 0, time.UTC)},
			Output: "010203Z",
		},
		{ // 3
			Params: map[string]string{"TZID": "America/New_York"},
			Data:   "010203",
			Input:  &Time{},
			Match:  &Time{Time: time.Date(0, 1, 1, 1, 2, 3, 0, l)},
			Output: "010203",
		},
		{ // 4
			Params: map[string]string{"TZID": "."},
			Data:   "131415",
			Input:  &Time{},
			Error:  errLocation,
		},
		{ // 5
			Params: map[string]string{"TZID": "America/New_York"},
			Data:   "131465",
			Input:  &Time{},
			Error: &time.ParseError{
				Layout:     "150405",
				Value:      "131465",
				LayoutElem: "05",
				Message:    ": second out of range",
			},
		},
		{ // 6
			Data:  "131465",
			Input: &Time{},
			Error: &time.ParseError{
				Layout:     "150405",
				Value:      "131465",
				LayoutElem: "05",
				Message:    ": second out of range",
			},
		},
		{ // 7
			Data:  "131465Z",
			Input: &Time{},
			Error: &time.ParseError{
				Layout:     "150405Z",
				Value:      "131465Z",
				LayoutElem: "05",
				ValueElem:  "Z",
				Message:    ": second out of range",
			},
		},
	})
}

func TestURI(t *testing.T) {
	u, _ := url.Parse("http://example.com")

	testType(t, []typeTest{
		{ // 1
			Data:   "http://example.com",
			Input:  new(URI),
			Match:  &URI{*u},
			Output: "http://example.com",
		},
		{ // 2
			Data:  "http://a%:b@example.com",
			Input: new(URI),
			Error: url.EscapeError("%"),
		},
	})
}

func TestUTCOffset(t *testing.T) {
	newUTC := func(i int) *UTCOffset {
		u := UTCOffset(i)

		return &u
	}

	testType(t, []typeTest{
		{ // 1
			Data:   "0100",
			Input:  new(UTCOffset),
			Match:  newUTC(3600),
			Output: "+0100",
		},
		{ // 2
			Data:   "0230",
			Input:  new(UTCOffset),
			Match:  newUTC(9000),
			Output: "+0230",
		},
		{ // 3
			Data:   "023045",
			Input:  new(UTCOffset),
			Match:  newUTC(9045),
			Output: "+023045",
		},
		{ // 4
			Data:   "+0230",
			Input:  new(UTCOffset),
			Match:  newUTC(9000),
			Output: "+0230",
		},
		{ // 5
			Data:   "-0230",
			Input:  new(UTCOffset),
			Match:  newUTC(-9000),
			Output: "-0230",
		},
		{ // 6
			Data:  "0260",
			Input: new(UTCOffset),
			Error: ErrInvalidOffset,
		},
		{ // 7
			Data:  "020060",
			Input: new(UTCOffset),
			Error: ErrInvalidOffset,
		},
		{ // 8
			Data:  "0261",
			Input: new(UTCOffset),
			Error: ErrInvalidOffset,
		},
		{ // 9
			Data:  "020061",
			Input: new(UTCOffset),
			Error: ErrInvalidOffset,
		},
		{ // 10
			Data:  "0",
			Input: new(UTCOffset),
			Error: ErrInvalidOffset,
		},
		{ // 11
			Data:  "00",
			Input: new(UTCOffset),
			Error: ErrInvalidOffset,
		},
		{ // 12
			Data:  "000",
			Input: new(UTCOffset),
			Error: ErrInvalidOffset,
		},
		{ // 13
			Data:  "00000",
			Input: new(UTCOffset),
			Error: ErrInvalidOffset,
		},
		{ // 14
			Data:  "T",
			Input: new(UTCOffset),
			Error: ErrInvalidOffset,
		},
		{ // 15
			Data:  "0000T",
			Input: new(UTCOffset),
			Error: ErrInvalidOffset,
		},
		{ // 16
			Data:  "000000T",
			Input: new(UTCOffset),
			Error: ErrInvalidOffset,
		},
		{ // 17
			Data:  "-0000",
			Input: new(UTCOffset),
			Error: ErrInvalidOffset,
		},
		{ // 18
			Data:  "-000000",
			Input: new(UTCOffset),
			Error: ErrInvalidOffset,
		},
	})
}

// TestUTCOffsetEncodeSign verifies that positive (and zero) offsets are
// encoded with an explicit '+' sign, as required by RFC 5545 §3.3.14
// (time-numzone = ("+" / "-") time-hour time-minute [time-second]).
// Regression test for https://github.com/MJKWoolnough/ics/issues/5.
func TestUTCOffsetEncodeSign(t *testing.T) {
	newUTC := func(i int) *UTCOffset {
		u := UTCOffset(i)

		return &u
	}

	testType(t, []typeTest{
		{ // 1: positive offset decoded from signed input
			Data:   "+0100",
			Input:  new(UTCOffset),
			Match:  newUTC(3600),
			Output: "+0100",
		},
		{ // 2: positive offset decoded from unsigned input
			Data:   "0230",
			Input:  new(UTCOffset),
			Match:  newUTC(9000),
			Output: "+0230",
		},
		{ // 3: positive offset with seconds
			Data:   "023045",
			Input:  new(UTCOffset),
			Match:  newUTC(9045),
			Output: "+023045",
		},
		{ // 4: zero offset
			Data:   "0000",
			Input:  new(UTCOffset),
			Match:  newUTC(0),
			Output: "+0000",
		},
		{ // 5: negative offset keeps its sign
			Data:   "-0230",
			Input:  new(UTCOffset),
			Match:  newUTC(-9000),
			Output: "-0230",
		},
	})
}
