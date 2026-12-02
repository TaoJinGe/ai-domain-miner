// Local OpenAI-compatible mock used only for automated/dev testing.
// It is never bundled into the desktop application and returns clearly fake data.
import http from "node:http";

const port = Number(process.env.MOCK_AI_PORT || 9292);
const roots = [
  "finora", "capita", "ledger", "market", "vaulta", "global", "north", "summit",
  "pulse", "orbit", "prism", "atlas", "nova", "ridge", "crest", "harbor",
];
const tails = ["ly", "ia", "ora", "ix", "on", "ary", "ent", "ova"];
let round = 0;

function generated(count) {
  round += 1;
  const out = [];
  const seen = new Set();
  for (let i = 0; i < count; i++) {
    const root = roots[(i + round * 3) % roots.length];
    const tail = tails[(i + round) % tails.length];
    let name = `${root}${tail}`.replace(/[^a-z]/g, "");
    if (name.length > 14) name = name.slice(0, 14);
    let n = 0;
    while (seen.has(name) || name.length < 4) {
      name = `${root}${tail}${String.fromCharCode(97 + (n % 26))}`;
      n += 1;
    }
    seen.add(name);
    out.push({ domain: `${name}.com`, meaning: "模拟含义：全球金融品牌" });
  }
  return out;
}

function scores(text) {
  const domains = [...text.matchAll(/^-\s+([a-z0-9.-]+\.[a-z]+)/gm)].map((m) => m[1]);
  return domains.map((domain, index) => ({
    domain,
    score: Number((9.1 + (index % 8) * 0.1).toFixed(1)),
    meaning: "模拟含义：金融资讯与长期品牌",
    reason: "模拟理由：简短、易记、契合金融资讯定位。",
    weakness: "模拟缺点：仍属普通组合，需要人工商标检索。",
  }));
}

const server = http.createServer((req, res) => {
  if (req.method !== "POST" || !req.url.endsWith("/chat/completions")) {
    res.writeHead(404, { "content-type": "application/json" });
    res.end(JSON.stringify({ error: { message: "not found" } }));
    return;
  }
  let body = "";
  req.on("data", (chunk) => (body += chunk));
  req.on("end", () => {
    let payload = {};
    try { payload = JSON.parse(body); } catch { /* ignore */ }
    const messages = payload.messages || [];
    const system = messages.find((m) => m.role === "system")?.content || "";
    const user = messages.find((m) => m.role === "user")?.content || "";
    let content;
    if (system.includes("connection test")) {
      content = "OK";
    } else if (system.includes("独立、严格的域名品牌评估顾问")) {
      content = JSON.stringify({ scores: scores(user) });
    } else {
      const matched = user.match(/生成数量：(\d+)/);
      const count = Math.max(1, Math.min(100, Number(matched?.[1] || 10)));
      content = JSON.stringify({ domains: generated(count) });
    }
    const response = {
      id: `mock-${Date.now()}`,
      object: "chat.completion",
      choices: [{ index: 0, message: { role: "assistant", content }, finish_reason: "stop" }],
      usage: { prompt_tokens: 120, completion_tokens: 80, total_tokens: 200 },
    };
    res.writeHead(200, { "content-type": "application/json" });
    res.end(JSON.stringify(response));
  });
});

server.listen(port, "127.0.0.1", () => {
  console.log(`[mock-ai] listening on http://127.0.0.1:${port}/v1`);
});
