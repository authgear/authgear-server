package validation_test

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"testing"
	"testing/iotest"

	. "github.com/smartystreets/goconvey/convey"

	"github.com/authgear/authgear-server/pkg/util/validation"
)

func TestSchemaValidate(t *testing.T) {
	ctx := context.Background()
	Convey("validate schema", t, func() {
		schema := validation.NewMultipartSchema("schemaA")
		schema.Add("schemaA", `
		{
			"type": "object",
			"properties": {
				"b": { "$ref": "#/$defs/schemaB" },
				"c": {
					"type": "array",
					"items": { "$ref": "#/$defs/schemaC" }
				}
			}
		}
`)
		schema.Add("schemaB", `
		{
			"type": "string",
			"minLength": 4
		}
`)
		schema.Add("schemaC", `
		{
			"type": "integer",
			"minimum": 5
		}
`)
		schema.Instantiate()

		err := schema.Validator().Validate(ctx, strings.NewReader(`
		{
		}
`))
		So(err, ShouldBeNil)

		err = schema.Validator().Validate(ctx, strings.NewReader(`
		{
			"b": "t",
			"c": [
				4,
				5
			]
		}
`))
		So(err, ShouldResemble, &validation.AggregatedError{
			Message: "invalid value",
			Errors: []validation.Error{
				{
					Location: "/b",
					Keyword:  "minLength",
					Info: map[string]any{
						"actual":   1.0,
						"expected": 4.0,
					},
				},
				{
					Location: "/c/0",
					Keyword:  "minimum",
					Info: map[string]any{
						"actual":  4.0,
						"minimum": 5.0,
					},
				},
			},
		})
	})

	Convey("custom origin validator", t, func() {
		schema := validation.NewMultipartSchema("schemaA")
		schema.Add("schemaA", `
		{
			"type": "object",
			"properties": {
				"b": { "$ref": "#/$defs/schemaB" }
			}
		}
`)
		schema.Add("schemaB", `
		{
			"type": "string",
			"format": "http_origin"
		}
`)

		schema.Instantiate()

		err := schema.Validator().Validate(ctx, strings.NewReader(`
		{
			"b": "http://abc"
		}
`))
		So(err, ShouldBeNil)

		err = schema.Validator().Validate(ctx, strings.NewReader(`
		{
			"b": "htt://abc"
		}
`))
		So(err, ShouldResemble, &validation.AggregatedError{
			Message: "invalid value",
			Errors: []validation.Error{
				{
					Location: "/b",
					Keyword:  "format",
					Info: map[string]any{
						"error":  "expect input URL with scheme http / https",
						"format": "http_origin",
					},
				},
			},
		})

		err = schema.Validator().Validate(ctx, strings.NewReader(`
		{
			"b": "http://"
		}
`))
		So(err, ShouldResemble, &validation.AggregatedError{
			Message: "invalid value",
			Errors: []validation.Error{
				{
					Location: "/b",
					Keyword:  "format",
					Info: map[string]any{
						"error":  "expect input URL with non-empty host",
						"format": "http_origin",
					},
				},
			},
		})

		err = schema.Validator().Validate(ctx, strings.NewReader(`
		{
			"b": "http://abc?x=hello"
		}
`))
		So(err, ShouldResemble, &validation.AggregatedError{
			Message: "invalid value",
			Errors: []validation.Error{
				{
					Location: "/b",
					Keyword:  "format",
					Info: map[string]any{
						"error":  "expect input URL without user info, path, query and fragment",
						"format": "http_origin",
					},
				},
			},
		})

		err = schema.Validator().Validate(ctx, strings.NewReader("{\n\t\"b\": \"abc://efg``\"\n}"))
		So(err, ShouldResemble, &validation.AggregatedError{
			Message: "invalid value",
			Errors: []validation.Error{
				{
					Location: "/b",
					Keyword:  "format",
					Info: map[string]any{
						"Err":    "`",
						"Op":     "parse",
						"URL":    "abc://efg``",
						"format": "http_origin",
					},
				},
			},
		})

	})
}

func TestSchemaValidatorParse(t *testing.T) {
	ctx := context.Background()
	Convey("Parse", t, func() {
		schema := validation.NewSimpleSchema(`{
			"type": "object",
			"properties": {
				"a": { "type": "string" }
			}
		}`)

		type T struct {
			A string `json:"a"`
		}

		test := func(input string, expectedOffset int64) {
			var value T
			err := schema.Validator().Parse(ctx, strings.NewReader(input), &value)

			var syntaxError *json.SyntaxError
			So(errors.As(err, &syntaxError), ShouldBeTrue)
			So(syntaxError.Error(), ShouldEqual, "unexpected end of JSON input")
			So(syntaxError.Offset, ShouldEqual, expectedOffset)
			So(value, ShouldResemble, T{})
		}

		Convey("return *json.SyntaxError on empty input", func() {
			test(``, 0)
		})

		Convey("return *json.SyntaxError on truncated input", func() {
			test(`{`, 1)
			test(`{"a"`, 4)
			test(`{"a":`, 5)
			test(`{"a":"b`, 7)
			test(`{"a":"b"`, 8)
			test(`{"a":"b",`, 9)
		})

		Convey("return *json.SyntaxError on truncated literal", func() {
			var value T
			err := schema.Validator().Parse(ctx, strings.NewReader(`{"a":nul`), &value)

			var syntaxError *json.SyntaxError
			So(errors.As(err, &syntaxError), ShouldBeTrue)
		})

		Convey("do not treat a read error as a syntax error", func() {
			r := io.MultiReader(strings.NewReader(`{"a":`), iotest.ErrReader(io.ErrUnexpectedEOF))

			var value T
			err := schema.Validator().Parse(ctx, r, &value)

			var syntaxError *json.SyntaxError
			So(errors.As(err, &syntaxError), ShouldBeFalse)
			So(errors.Is(err, io.ErrUnexpectedEOF), ShouldBeTrue)
		})

		Convey("parse complete input", func() {
			var value T
			err := schema.Validator().Parse(ctx, strings.NewReader(`{"a":"b"}`), &value)
			So(err, ShouldBeNil)
			So(value, ShouldResemble, T{A: "b"})
		})
	})
}
