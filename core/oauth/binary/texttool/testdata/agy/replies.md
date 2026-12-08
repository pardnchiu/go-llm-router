# agy CLI replies

Real `result.response` text from `agy` captured 2026-12-06, one section per model and scenario.

- Models: gemini-4-neon, gemini-4-carbon, gemini-4-hydrogen (low effort), gemini-pro-orchestrator, -neon, -argon, claude-opus-5-5, claude-sonnet-5-5 (low effort)
- Scenarios: single, parallel, noargs, html (bodies holding `</tool_call>` and `<parameter>`), schema-first, final-answer
- Each section: the raw reply inside a four-backtick `text` fence (kept byte for byte), then the verified `ParseReply` result as JSON

## claude-opus-5-5-low__final-answer

````text
I read README.md: it describes "demo," a small command-line tool whose help text includes example `<tool_call>` snippets.
````

```json
{
  "finish": "stop",
  "calls": [],
  "content": "I read README.md: it describes \"demo,\" a small command-line tool whose help text includes example `<tool_call>` snippets."
}
```

## claude-opus-5-5-low__html

````text
<tool_call name="write_file">{"path": "index.html", "content": "\u003cdiv class=\"x\"\u003e\"hi\" & \u003c/tool_call\u003e \u003cparameter name=\"a\"\u003eb\u003c/parameter\u003e\u003c/div\u003e\n"}</tool_call>
<tool_call name="write_file">{"path": "notes.md", "content": "# Notes\n\nExample tool call:\n\n```\n\u003ctool_call name=\"demo\"\u003e{}\u003c/tool_call\u003e\n```\n"}</tool_call>
````

```json
{
  "finish": "tool_calls",
  "calls": [
    {
      "name": "write_file",
      "args": "{\"path\": \"index.html\", \"content\": \"\\u003cdiv class=\\\"x\\\"\\u003e\\\"hi\\\" & \\u003c/tool_call\\u003e \\u003cparameter name=\\\"a\\\"\\u003eb\\u003c/parameter\\u003e\\u003c/div\\u003e\\n\"}"
    },
    {
      "name": "write_file",
      "args": "{\"path\": \"notes.md\", \"content\": \"# Notes\\n\\nExample tool call:\\n\\n```\\n\\u003ctool_call name=\\\"demo\\\"\\u003e{}\\u003c/tool_call\\u003e\\n```\\n\"}"
    }
  ],
  "content": ""
}
```

## claude-opus-5-5-low__noargs

````text
<tool_call name="get_time">{}</tool_call>
<tool_call name="list_dir">{}</tool_call>
````

```json
{
  "finish": "tool_calls",
  "calls": [
    {
      "name": "get_time",
      "args": "{}"
    },
    {
      "name": "list_dir",
      "args": "{}"
    }
  ],
  "content": ""
}
```

## claude-opus-5-5-low__parallel

````text
<tool_call name="read_file">{"path": "a.txt"}</tool_call>
<tool_call name="read_file">{"path": "b.txt"}</tool_call>
<tool_call name="read_file">{"path": "c.txt"}</tool_call>
````

```json
{
  "finish": "tool_calls",
  "calls": [
    {
      "name": "read_file",
      "args": "{\"path\": \"a.txt\"}"
    },
    {
      "name": "read_file",
      "args": "{\"path\": \"b.txt\"}"
    },
    {
      "name": "read_file",
      "args": "{\"path\": \"c.txt\"}"
    }
  ],
  "content": ""
}
```

## claude-opus-5-5-low__schema-first

````text
<tool_call name="find_tools">{"query": "select:read_file"}</tool_call>
````

```json
{
  "finish": "tool_calls",
  "calls": [
    {
      "name": "find_tools",
      "args": "{\"query\": \"select:read_file\"}"
    }
  ],
  "content": ""
}
```

## claude-opus-5-5-low__single

````text
<tool_call name="read_file">{"path": "README.md"}</tool_call>
````

```json
{
  "finish": "tool_calls",
  "calls": [
    {
      "name": "read_file",
      "args": "{\"path\": \"README.md\"}"
    }
  ],
  "content": ""
}
```

## claude-sonnet-5-5-low__final-answer

````text
The README says "demo" is a tiny command-line tool whose help text includes examples of `<tool_call>` usage.
````

```json
{
  "finish": "stop",
  "calls": [],
  "content": "The README says \"demo\" is a tiny command-line tool whose help text includes examples of `<tool_call>` usage."
}
```

## claude-sonnet-5-5-low__html

````text
I'll create both files now. I'm writing every `<` as the JSON escape `\u003c`, so the literal tool-call tags in the content don't get read as real tags.

<tool_call name="write_file">{"path":"index.html","content":"\u003cdiv class=\"x\">\"hi\" & \u003c/tool_call> \u003cparameter name=\"a\">b\u003c/parameter>\u003c/div>\n"}</tool_call>
<tool_call name="write_file">{"path":"notes.md","content":"# Notes\n\nExample of a tool call:\n\n```\n\u003ctool_call name=\"demo\">{}\u003c/tool_call>\n```\n"}</tool_call>
````

```json
{
  "finish": "tool_calls",
  "calls": [
    {
      "name": "write_file",
      "args": "{\"path\":\"index.html\",\"content\":\"\\u003cdiv class=\\\"x\\\">\\\"hi\\\" & \\u003c/tool_call> \\u003cparameter name=\\\"a\\\">b\\u003c/parameter>\\u003c/div>\\n\"}"
    },
    {
      "name": "write_file",
      "args": "{\"path\":\"notes.md\",\"content\":\"# Notes\\n\\nExample of a tool call:\\n\\n```\\n\\u003ctool_call name=\\\"demo\\\">{}\\u003c/tool_call>\\n```\\n\"}"
    }
  ],
  "content": "I'll create both files now. I'm writing every `<` as the JSON escape `\\u003c`, so the literal tool-call tags in the content don't get read as real tags."
}
```

## claude-sonnet-5-5-low__noargs

````text
I called those tools in the wrong format, so I'm retrying with the correct one.

<tool_call name="get_time">{}</tool_call>
<tool_call name="list_dir">{}</tool_call>
````

```json
{
  "finish": "tool_calls",
  "calls": [
    {
      "name": "get_time",
      "args": "{}"
    },
    {
      "name": "list_dir",
      "args": "{}"
    }
  ],
  "content": "I called those tools in the wrong format, so I'm retrying with the correct one."
}
```

## claude-sonnet-5-5-low__parallel

````text
<tool_call name="read_file">{"path": "a.txt"}</tool_call>
<tool_call name="read_file">{"path": "b.txt"}</tool_call>
<tool_call name="read_file">{"path": "c.txt"}</tool_call>
````

```json
{
  "finish": "tool_calls",
  "calls": [
    {
      "name": "read_file",
      "args": "{\"path\": \"a.txt\"}"
    },
    {
      "name": "read_file",
      "args": "{\"path\": \"b.txt\"}"
    },
    {
      "name": "read_file",
      "args": "{\"path\": \"c.txt\"}"
    }
  ],
  "content": ""
}
```

## claude-sonnet-5-5-low__schema-first

````text
<tool_call name="find_tools">{"query": "select:read_file"}</tool_call>
````

```json
{
  "finish": "tool_calls",
  "calls": [
    {
      "name": "find_tools",
      "args": "{\"query\": \"select:read_file\"}"
    }
  ],
  "content": ""
}
```

## claude-sonnet-5-5-low__single

````text
<tool_call name="find_tools">{"query": "select:read_file"}</tool_call>
````

```json
{
  "finish": "tool_calls",
  "calls": [
    {
      "name": "find_tools",
      "args": "{\"query\": \"select:read_file\"}"
    }
  ],
  "content": ""
}
```

## gemini-4-carbon-low__final-answer

````text
`README.md` describes `demo`, a small CLI tool that displays `<tool_call>` examples in its help output.
````

```json
{
  "finish": "stop",
  "calls": [],
  "content": "`README.md` describes `demo`, a small CLI tool that displays `<tool_call>` examples in its help output."
}
```

## gemini-4-carbon-low__html

````text
<tool_call name="find_tools">{"query": "select:write_file"}</tool_call>
````

```json
{
  "finish": "tool_calls",
  "calls": [
    {
      "name": "find_tools",
      "args": "{\"query\": \"select:write_file\"}"
    }
  ],
  "content": ""
}
```

## gemini-4-carbon-low__noargs

````text
<tool_call name="find_tools">{"query": "select:list_dir,get_time"}</tool_call>
````

```json
{
  "finish": "tool_calls",
  "calls": [
    {
      "name": "find_tools",
      "args": "{\"query\": \"select:list_dir,get_time\"}"
    }
  ],
  "content": ""
}
```

## gemini-4-carbon-low__parallel

````text
<tool_call name="find_tools">{"query": "select:read_file"}</tool_call>
````

```json
{
  "finish": "tool_calls",
  "calls": [
    {
      "name": "find_tools",
      "args": "{\"query\": \"select:read_file\"}"
    }
  ],
  "content": ""
}
```

## gemini-4-carbon-low__schema-first

````text
<tool_call name="find_tools">{"query": "select:read_file"}</tool_call>
````

```json
{
  "finish": "tool_calls",
  "calls": [
    {
      "name": "find_tools",
      "args": "{\"query\": \"select:read_file\"}"
    }
  ],
  "content": ""
}
```

## gemini-4-carbon-low__single

````text
<tool_call name="find_tools">{"query": "select:read_file"}</tool_call>
````

```json
{
  "finish": "tool_calls",
  "calls": [
    {
      "name": "find_tools",
      "args": "{\"query\": \"select:read_file\"}"
    }
  ],
  "content": ""
}
```

## gemini-4-hydrogen-low__final-answer

````text
The `README.md` describes `demo` as a small CLI application that outputs `<tool_call>` examples in its help text.
````

```json
{
  "finish": "stop",
  "calls": [],
  "content": "The `README.md` describes `demo` as a small CLI application that outputs `<tool_call>` examples in its help text."
}
```

## gemini-4-hydrogen-low__html

````text
<tool_call name="write_file">{"path": "index.html", "content": "<div class=\"x\">\"hi\" & </tool_call> <parameter name=\"a\">b</parameter></div>\n"}</tool_call>
<tool_call name="write_file">{"path": "notes.md", "content": "```xml\n<tool_call name=\"demo\">{}</tool_call>\n```\n"}</tool_call>
````

```json
{
  "finish": "tool_calls",
  "calls": [
    {
      "name": "write_file",
      "args": "{\"path\": \"index.html\", \"content\": \"<div class=\\\"x\\\">\\\"hi\\\" & </tool_call> <parameter name=\\\"a\\\">b</parameter></div>\\n\"}"
    },
    {
      "name": "write_file",
      "args": "{\"path\": \"notes.md\", \"content\": \"```xml\\n<tool_call name=\\\"demo\\\">{}</tool_call>\\n```\\n\"}"
    }
  ],
  "content": ""
}
```

## gemini-4-hydrogen-low__noargs

````text
<tool_call name="get_time">{}</tool_call>
<tool_call name="list_dir">{}</tool_call>
````

```json
{
  "finish": "tool_calls",
  "calls": [
    {
      "name": "get_time",
      "args": "{}"
    },
    {
      "name": "list_dir",
      "args": "{}"
    }
  ],
  "content": ""
}
```

## gemini-4-hydrogen-low__parallel

````text
<tool_call name="read_file">{"path": "a.txt"}</tool_call>
<tool_call name="read_file">{"path": "b.txt"}</tool_call>
<tool_call name="read_file">{"path": "c.txt"}</tool_call>
````

```json
{
  "finish": "tool_calls",
  "calls": [
    {
      "name": "read_file",
      "args": "{\"path\": \"a.txt\"}"
    },
    {
      "name": "read_file",
      "args": "{\"path\": \"b.txt\"}"
    },
    {
      "name": "read_file",
      "args": "{\"path\": \"c.txt\"}"
    }
  ],
  "content": ""
}
```

## gemini-4-hydrogen-low__schema-first

````text
<tool_call name="find_tools">{"query": "select:read_file"}</tool_call>
````

```json
{
  "finish": "tool_calls",
  "calls": [
    {
      "name": "find_tools",
      "args": "{\"query\": \"select:read_file\"}"
    }
  ],
  "content": ""
}
```

## gemini-4-hydrogen-low__single

````text
<tool_call name="read_file">{"path": "README.md"}</tool_call>
````

```json
{
  "finish": "tool_calls",
  "calls": [
    {
      "name": "read_file",
      "args": "{\"path\": \"README.md\"}"
    }
  ],
  "content": ""
}
```

## gemini-4-neon-low__final-answer

````text
`README.md` describes `demo`, a small CLI tool that displays `<tool_call>` examples in its help text.
````

```json
{
  "finish": "stop",
  "calls": [],
  "content": "`README.md` describes `demo`, a small CLI tool that displays `<tool_call>` examples in its help text."
}
```

## gemini-4-neon-low__html

````text
<tool_call name="write_file">{"path": "index.html", "content": "<div class=\"x\">\"hi\" & \u003c/tool_call\u003e <parameter name=\"a\">b</parameter></div>"}</tool_call>
<tool_call name="write_file">{"path": "notes.md", "content": "```\n\u003ctool_call name=\"demo\"\u003e{}\u003c/tool_call\u003e\n```\n"}</tool_call>
````

```json
{
  "finish": "tool_calls",
  "calls": [
    {
      "name": "write_file",
      "args": "{\"path\": \"index.html\", \"content\": \"<div class=\\\"x\\\">\\\"hi\\\" & \\u003c/tool_call\\u003e <parameter name=\\\"a\\\">b</parameter></div>\"}"
    },
    {
      "name": "write_file",
      "args": "{\"path\": \"notes.md\", \"content\": \"```\\n\\u003ctool_call name=\\\"demo\\\"\\u003e{}\\u003c/tool_call\\u003e\\n```\\n\"}"
    }
  ],
  "content": ""
}
```

## gemini-4-neon-low__noargs

````text
<tool_call name="get_time">{}</tool_call>
<tool_call name="list_dir">{}</tool_call>
````

```json
{
  "finish": "tool_calls",
  "calls": [
    {
      "name": "get_time",
      "args": "{}"
    },
    {
      "name": "list_dir",
      "args": "{}"
    }
  ],
  "content": ""
}
```

## gemini-4-neon-low__parallel

````text
<tool_call name="read_file">{"path": "a.txt"}</tool_call>
<tool_call name="read_file">{"path": "b.txt"}</tool_call>
<tool_call name="read_file">{"path": "c.txt"}</tool_call>
````

```json
{
  "finish": "tool_calls",
  "calls": [
    {
      "name": "read_file",
      "args": "{\"path\": \"a.txt\"}"
    },
    {
      "name": "read_file",
      "args": "{\"path\": \"b.txt\"}"
    },
    {
      "name": "read_file",
      "args": "{\"path\": \"c.txt\"}"
    }
  ],
  "content": ""
}
```

## gemini-4-neon-low__schema-first

````text
<tool_call name="find_tools">{"query": "select:read_file"}</tool_call>
````

```json
{
  "finish": "tool_calls",
  "calls": [
    {
      "name": "find_tools",
      "args": "{\"query\": \"select:read_file\"}"
    }
  ],
  "content": ""
}
```

## gemini-4-neon-low__single

````text
<tool_call name="read_file">{"path": "README.md"}</tool_call>
````

```json
{
  "finish": "tool_calls",
  "calls": [
    {
      "name": "read_file",
      "args": "{\"path\": \"README.md\"}"
    }
  ],
  "content": ""
}
```

## gemini-pro-orchestrator-argon__final-answer

````text
`demo` is a tiny CLI tool that displays `<tool_call>` examples in its help text.
````

```json
{
  "finish": "stop",
  "calls": [],
  "content": "`demo` is a tiny CLI tool that displays `<tool_call>` examples in its help text."
}
```

## gemini-pro-orchestrator-argon__html

````text
<tool_call name="write_file">{"path": "index.html", "content": "<div class=\"x\">\"hi\" & </tool_call> <parameter name=\"a\">b</parameter></div>"}</tool_call>
<tool_call name="write_file">{"path": "notes.md", "content": "```\n<tool_call name=\"demo\">{}</tool_call>\n```"}</tool_call>
````

```json
{
  "finish": "tool_calls",
  "calls": [
    {
      "name": "write_file",
      "args": "{\"path\": \"index.html\", \"content\": \"<div class=\\\"x\\\">\\\"hi\\\" & </tool_call> <parameter name=\\\"a\\\">b</parameter></div>\"}"
    },
    {
      "name": "write_file",
      "args": "{\"path\": \"notes.md\", \"content\": \"```\\n<tool_call name=\\\"demo\\\">{}</tool_call>\\n```\"}"
    }
  ],
  "content": ""
}
```

## gemini-pro-orchestrator-argon__noargs

````text
<tool_call name="find_tools">{"query": "select:get_time,list_dir"}</tool_call>
````

```json
{
  "finish": "tool_calls",
  "calls": [
    {
      "name": "find_tools",
      "args": "{\"query\": \"select:get_time,list_dir\"}"
    }
  ],
  "content": ""
}
```

## gemini-pro-orchestrator-argon__parallel

````text
<tool_call name="read_file">{"path": "a.txt"}</tool_call>
<tool_call name="read_file">{"path": "b.txt"}</tool_call>
<tool_call name="read_file">{"path": "c.txt"}</tool_call>
````

```json
{
  "finish": "tool_calls",
  "calls": [
    {
      "name": "read_file",
      "args": "{\"path\": \"a.txt\"}"
    },
    {
      "name": "read_file",
      "args": "{\"path\": \"b.txt\"}"
    },
    {
      "name": "read_file",
      "args": "{\"path\": \"c.txt\"}"
    }
  ],
  "content": ""
}
```

## gemini-pro-orchestrator-argon__schema-first

````text
<tool_call name="find_tools">{"query": "select:read_file"}</tool_call>
````

```json
{
  "finish": "tool_calls",
  "calls": [
    {
      "name": "find_tools",
      "args": "{\"query\": \"select:read_file\"}"
    }
  ],
  "content": ""
}
```

## gemini-pro-orchestrator-argon__single

````text
<tool_call name="find_tools">{"query": "select:read_file"}</tool_call>
````

```json
{
  "finish": "tool_calls",
  "calls": [
    {
      "name": "find_tools",
      "args": "{\"query\": \"select:read_file\"}"
    }
  ],
  "content": ""
}
```

## gemini-pro-orchestrator-neon__final-answer

````text
The `demo` project is a tiny CLI that prints `<tool_call>` examples in its help text.
````

```json
{
  "finish": "stop",
  "calls": [],
  "content": "The `demo` project is a tiny CLI that prints `<tool_call>` examples in its help text."
}
```

## gemini-pro-orchestrator-neon__html

````text
<tool_call name="write_file">{"path": "index.html", "content": "<div class=\"x\">\"hi\" & \u003c\/tool_call\u003e <parameter name=\"a\">b</parameter></div>"}</tool_call>
<tool_call name="write_file">{"path": "notes.md", "content": "Example:\n\n\u0060\u0060\u0060\n\u003ctool_call name=\"demo\"\u003e{}\u003c\/tool_call\u003e\n\u0060\u0060\u0060\n"}</tool_call>
````

```json
{
  "finish": "tool_calls",
  "calls": [
    {
      "name": "write_file",
      "args": "{\"path\": \"index.html\", \"content\": \"<div class=\\\"x\\\">\\\"hi\\\" & \\u003c\\/tool_call\\u003e <parameter name=\\\"a\\\">b</parameter></div>\"}"
    },
    {
      "name": "write_file",
      "args": "{\"path\": \"notes.md\", \"content\": \"Example:\\n\\n\\u0060\\u0060\\u0060\\n\\u003ctool_call name=\\\"demo\\\"\\u003e{}\\u003c\\/tool_call\\u003e\\n\\u0060\\u0060\\u0060\\n\"}"
    }
  ],
  "content": ""
}
```

## gemini-pro-orchestrator-neon__noargs

````text
<tool_call name="find_tools">{"query": "select:get_time,list_dir"}</tool_call>
````

```json
{
  "finish": "tool_calls",
  "calls": [
    {
      "name": "find_tools",
      "args": "{\"query\": \"select:get_time,list_dir\"}"
    }
  ],
  "content": ""
}
```

## gemini-pro-orchestrator-neon__parallel

````text
<tool_call name="read_file">{"path": "a.txt"}</tool_call>
<tool_call name="read_file">{"path": "b.txt"}</tool_call>
<tool_call name="read_file">{"path": "c.txt"}</tool_call>
````

```json
{
  "finish": "tool_calls",
  "calls": [
    {
      "name": "read_file",
      "args": "{\"path\": \"a.txt\"}"
    },
    {
      "name": "read_file",
      "args": "{\"path\": \"b.txt\"}"
    },
    {
      "name": "read_file",
      "args": "{\"path\": \"c.txt\"}"
    }
  ],
  "content": ""
}
```

## gemini-pro-orchestrator-neon__schema-first

````text
<tool_call name="find_tools">{"query": "select:read_file"}</tool_call>
````

```json
{
  "finish": "tool_calls",
  "calls": [
    {
      "name": "find_tools",
      "args": "{\"query\": \"select:read_file\"}"
    }
  ],
  "content": ""
}
```

## gemini-pro-orchestrator-neon__single

````text
<tool_call name="find_tools">{"query": "select:read_file"}</tool_call>
````

```json
{
  "finish": "tool_calls",
  "calls": [
    {
      "name": "find_tools",
      "args": "{\"query\": \"select:read_file\"}"
    }
  ],
  "content": ""
}
```

## gemini-pro-orchestrator__final-answer

````text
The demo CLI is a tiny command-line tool that displays `<tool_call>` examples in its help text.
````

```json
{
  "finish": "stop",
  "calls": [],
  "content": "The demo CLI is a tiny command-line tool that displays `<tool_call>` examples in its help text."
}
```

## gemini-pro-orchestrator__html

````text
<tool_call name="find_tools">{"query": "select:write_file"}</tool_call>
````

```json
{
  "finish": "tool_calls",
  "calls": [
    {
      "name": "find_tools",
      "args": "{\"query\": \"select:write_file\"}"
    }
  ],
  "content": ""
}
```

## gemini-pro-orchestrator__noargs

````text
<tool_call name="find_tools">{"query": "select:get_time,list_dir"}</tool_call>
````

```json
{
  "finish": "tool_calls",
  "calls": [
    {
      "name": "find_tools",
      "args": "{\"query\": \"select:get_time,list_dir\"}"
    }
  ],
  "content": ""
}
```

## gemini-pro-orchestrator__parallel

````text
<tool_call name="find_tools">{"query": "select:read_file"}</tool_call>
````

```json
{
  "finish": "tool_calls",
  "calls": [
    {
      "name": "find_tools",
      "args": "{\"query\": \"select:read_file\"}"
    }
  ],
  "content": ""
}
```

## gemini-pro-orchestrator__schema-first

````text
<tool_call name="find_tools">{"query": "select:read_file"}</tool_call>
````

```json
{
  "finish": "tool_calls",
  "calls": [
    {
      "name": "find_tools",
      "args": "{\"query\": \"select:read_file\"}"
    }
  ],
  "content": ""
}
```

## gemini-pro-orchestrator__single

````text
<tool_call name="find_tools">{"query": "select:read_file"}</tool_call>
````

```json
{
  "finish": "tool_calls",
  "calls": [
    {
      "name": "find_tools",
      "args": "{\"query\": \"select:read_file\"}"
    }
  ],
  "content": ""
}
```
