package reportfmt

func init() { register("draft", "label", func(s string) string { return lower(s) }) }
