// Go QA v8 business display. Source facts sindresorhus/humanize-string at README blob 8419b1c75d2cee0be855a57e650f253b985dba7b.
package reportfmt

func init() {
	register("humanizeString", "label", func(s string) string { return first(lower(split(s))) })
}
