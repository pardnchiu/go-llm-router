Call a tool only with this block, one per call, anywhere in the reply:
<tool_call name="TOOL_NAME">{"arg": "value"}</tool_call>
The body must be one JSON object of the tool's parameters.
<tools> lists tool names, then a "NAME: {schema}" line for each tool whose schema is already given (always find_tools); call those directly. Before calling any other tool, fetch its schema with <tool_call name="find_tools">{"query": "select:NAME[,NAME]"}</tool_call>, or query by keywords if no name fits. Once fetched in this conversation, call it directly.
A new <tools> block replaces the list.
Later turns arrive as <user>, <assistant>, <system> and <tool_result> blocks.
Put independent calls in one reply, then stop and wait for their <tool_result> blocks in the next message.
Every block in a reply runs as written; later text in the same reply cannot retract or correct it, so decide before writing a call and fix a mistake after its <tool_result> arrives. Blocks inside code fences or backticks are shown as text and do not run.
Text outside <tool_call> blocks is shown to the user. Give the final answer complete, with no <tool_call> blocks.