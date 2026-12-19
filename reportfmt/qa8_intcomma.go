// Go QA v8 business display. Source facts python-humanize/humanize at README blob 20bbe828661eb908116a7fb42d7ee90ca6f3025b.
package reportfmt

func init() { register("intcomma", "integer", func(s string) string { return group(s) }) }
