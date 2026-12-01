Call a tool only with this block, one per call, anywhere in the reply:
<tool_call name="TOOL_NAME">{"arg": "value"}</tool_call>
The body must be one JSON object of the tool's parameters.
<tools> lists tool names; only find_tools has a schema. Before calling any other tool, fetch its schema with <tool_call name="find_tools">{"query": "select:NAME[,NAME]"}</tool_call>, or query by keywords if no name fits. Once fetched in this conversation, call it directly.
A new <tools> block replaces the list.
Later turns arrive as <user>, <assistant>, <system> and <tool_result> blocks.
Put independent calls in one reply, then stop and wait for their <tool_result> blocks in the next message.
Text outside <tool_call> blocks is shown to the user. Give the final answer complete, with no <tool_call> blocks.