Frontend chat integration guide (FE → BE → OpenAI → FE)

Pattern
- Always POST user text to /api/llm.
- Render the server’s `response` (LLM-authored) as the assistant message.
- Use optional `step` and `missing` to guide UI placeholders or hints (don’t render them as chat bubbles).

Minimal examples

Vanilla JS
```
async function sendMessage(userText) {
  const res = await fetch('/api/llm', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ prompt: userText })
  });
  const data = await res.json();
  // Show LLM-authored message
  addMessage({ role: 'assistant', content: data.response });
  // Optional: guide input
  if (data.step && Array.isArray(data.missing) && data.missing.length) {
    setInputPlaceholder(`Lengkapi: ${data.missing[0]}`);
  } else {
    setInputPlaceholder('Tulis pesan…');
  }
}
```

React (concise)
```
const sendMessage = async (text) => {
  setMessages(m => [...m, { role: 'user', content: text }]);
  const res = await fetch('/api/llm', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify({ prompt: text })
  });
  const data = await res.json();
  setMessages(m => [...m, { role: 'assistant', content: data.response }]);
  if (data.step && data.missing?.length) {
    setPlaceholder(`Lengkapi: ${data.missing[0]}`);
  } else {
    setPlaceholder('Tulis pesan…');
  }
};
```

Notes
- Inline confirmation like "konfirmasi: ya" works in the same prompt to commit changes.
- To reset context quickly: send "ganti topik" or "reset"; BE will confirm and restart.
- If you keep using /api/prompt, it now also proxies to OpenAI, but /api/llm is recommended.
