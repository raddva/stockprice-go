const $ = id => document.getElementById(id);
let lastData = null, lastAlgos = [], charts = [];

const SRC = { asli: "asli (sampel CSV)", diperluas: "diperluas ±1%", sintetis: "sintetis" };
const SCN = { best: "Terbaik", average: "Rata-rata", worst: "Terburuk" };
const SCN_DESC = {
  best: "Target tepat di elemen tengah, ditemukan pada langkah ke-1 → O(1).",
  average: "Target dipilih acak dari data yang ada → O(log n).",
  worst: "Target tidak ada di data, langkah maksimum ⌊log₂ n⌋ + 1 → O(log n).",
};

function show(kind, text) {
  $("msg").innerHTML = text ? `<div class="msg ${kind}"></div>` : "";
  if (text) $("msg").firstChild.textContent = text;
}

async function api(path, opts) {
  const res = await fetch(path, opts);
  const data = await res.json();
  if (!res.ok) throw new Error(data.error || "terjadi kesalahan");
  return data;
}

document.querySelectorAll(".tab[data-tab]").forEach(btn => btn.onclick = () => {
  document.querySelectorAll(".tab[data-tab]").forEach(b => b.classList.toggle("active", b === btn));
  ["bench", "search", "lookup", "info"].forEach(t => $("tab-" + t).classList.toggle("hidden", t !== btn.dataset.tab));
});

$("file").onchange = async e => {
  const f = e.target.files[0];
  const fd = new FormData();
  if (f) fd.append("file", f);
  try {
    const d = await api("/api/upload", { method: "POST", body: fd });
    const info = `${d.count} data close price dimuat, ${d.dated} di antaranya punya tanggal valid.`;
    $("dsInfo").textContent = d.count ? info : "Tanpa CSV, aplikasi memakai data sintetis.";
    show("ok", d.count ? info : "");
  } catch (err) { show("err", err.message); e.target.value = ""; }
};

$("run").onclick = async () => {
  show("", "");
  const sizes = $("sizes").value.split(",").map(s => s.trim()).filter(Boolean).map(Number);
  if (!sizes.length || sizes.some(n => !Number.isInteger(n) || n < 1)) {
    return show("err", "Format ukuran input tidak valid. Contoh: 1, 10, 100, 1000");
  }
  const algos = [...document.querySelectorAll(".algo:checked")].map(c => c.value);
  if (!algos.length) return show("err", "Pilih minimal satu algoritma.");

  $("run").disabled = true; $("run").textContent = "Menjalankan...";
  try {
    const d = await api("/api/benchmark", {
      method: "POST", headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ sizes, algos, scenario: $("scenario").value, repeats: +$("repeats").value }),
    });
    render(d, algos);
  } catch (err) { show("err", err.message); }
  $("run").disabled = false; $("run").textContent = "Jalankan Benchmark";
};

function tableHTML(rows, algos) {
  const it = algos.includes("iterative"), rec = algos.includes("recursive");
  let h = "<tr><th>Input Size (n)</th>";
  if (it) h += "<th>Iteratif (ns)</th>";
  if (rec) h += "<th>Rekursif (ns)</th>";
  if (it && rec) h += "<th>Rasio Rek/Iter</th>";
  h += "<th>Langkah (rata-rata)</th><th>Sumber data</th></tr>";
  for (const r of rows) {
    h += `<tr><td>${r.n}</td>`;
    if (it) h += `<td>${r.iterative}</td>`;
    if (rec) h += `<td>${r.recursive}</td>`;
    if (it && rec) h += `<td>${r.ratio ?? "-"}</td>`;
    h += `<td>${r.steps}</td><td>${SRC[r.source] || r.source}</td></tr>`;
  }
  return h;
}

function makeChart(canvas, rows, scenario) {
  const css = getComputedStyle(document.documentElement);
  const sets = [];
  if (rows[0].iterative != null) sets.push({ label: "Iteratif", color: css.getPropertyValue("--it").trim(), key: "iterative" });
  if (rows[0].recursive != null) sets.push({ label: "Rekursif", color: css.getPropertyValue("--rec").trim(), key: "recursive" });
  return new Chart(canvas, {
    type: "line",
    data: { datasets: sets.map(s => ({
      label: s.label, borderColor: s.color, backgroundColor: s.color,
      data: rows.map(r => ({ x: r.n, y: r[s.key] })), tension: 0.2, pointRadius: 4,
    })) },
    options: {
      responsive: true, maintainAspectRatio: false,
      scales: {
        x: { type: $("logx").checked ? "logarithmic" : "linear", title: { display: true, text: "Ukuran input (n)" } },
        y: { beginAtZero: true, title: { display: true, text: "Waktu per pencarian (ns)" } },
      },
      plugins: { title: { display: true, text: `Running time, skenario ${SCN[scenario]}` } },
    },
  });
}

function render(d, algos) {
  lastData = d; lastAlgos = algos;
  $("empty").classList.add("hidden");
  $("result").classList.remove("hidden");

  const kinds = new Set(d.results.flatMap(r => r.rows.map(x => x.source)));
  let note = "";
  if (kinds.has("diperluas"))
    note += `<div class="msg info"><b>Perhatian, sebagian data tidak asli.</b> CSV hanya punya ${d.source} baris. Baris tabel dengan
      sumber <b>diperluas</b> memakai data yang diambil ulang dari harga asli dengan variasi acak ±1% agar n bisa lebih besar.
      Itu sah untuk mengukur waktu algoritma (yang dihitung adalah jumlah langkah terhadap n), tetapi harga-harganya bukan harga pasar sebenarnya.
      Baris <b>asli</b> memakai sampel acak dari harga close CSV.</div>`;
  if (kinds.has("sintetis"))
    note += `<div class="msg info">Tidak ada CSV: seluruh data <b>sintetis</b> (harga acak). Unggah CSV agar memakai harga saham asli.</div>`;
  $("note").innerHTML = note;

  charts.forEach(c => c.destroy()); charts = [];
  const box = $("sections"); box.innerHTML = "";
  for (const res of d.results) {
    const sec = document.createElement("div");
    sec.className = "scn";
    sec.innerHTML = `<h3>Skenario ${SCN[res.scenario]}</h3>
      <p class="hint">${SCN_DESC[res.scenario]}</p>
      <table>${tableHTML(res.rows, algos)}</table>
      <div class="chart-wrap"><canvas></canvas></div>`;
    box.appendChild(sec);
    if (typeof Chart === "undefined") {
      sec.querySelector(".chart-wrap").innerHTML = '<div class="msg err">Grafik tidak bisa dimuat (Chart.js tidak tersedia). Tabel tetap valid.</div>';
    } else {
      charts.push(makeChart(sec.querySelector("canvas"), res.rows, res.scenario));
    }
  }
}
$("logx").onchange = () => { if (lastData) render(lastData, lastAlgos); };

$("csvBtn").onclick = () => {
  const lines = ["scenario,n,iterative_ns,recursive_ns,ratio,steps,source"];
  for (const res of lastData.results)
    for (const r of res.rows)
      lines.push([res.scenario, r.n, r.iterative ?? "", r.recursive ?? "", r.ratio ?? "", r.steps, r.source].join(","));
  const a = document.createElement("a");
  a.href = URL.createObjectURL(new Blob([lines.join("\n")], { type: "text/csv" }));
  a.download = "hasil_benchmark.csv"; a.click();
};

$("searchBtn").onclick = async () => {
  show("", "");
  try {
    const t = $("target").value;
    const d = await api("/api/search", {
      method: "POST", headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ n: +$("nDemo").value, target: t === "" ? null : +t }),
    });
    $("searchOut").innerHTML = `
      <p class="hint">Rentang data: ${d.min.toFixed(2)} – ${d.max.toFixed(2)} (terurut ascending). Target: ${d.target}</p>
      <div class="row">
        <div class="metric"><b>${d.iterative}</b><span>Iteratif (indeks)</span></div>
        <div class="metric"><b>${d.recursive}</b><span>Rekursif (indeks)</span></div>
      </div>
      <div class="msg ${d.found ? "ok" : "err"}" style="margin-top:12px">${d.found ? "Ditemukan di indeks " + d.iterative : "Harga tidak ditemukan."}</div>`;
  } catch (err) { show("err", err.message); }
};

$("lkBy").onchange = () => {
  const byDate = $("lkBy").value === "date";
  $("lkLabel").textContent = byDate ? "Tanggal (YYYY-MM-DD)" : "Harga penutupan";
  $("lkVal").placeholder = byDate ? "2019-05-14" : "1.05";
  $("lkVal").value = "";
};
$("lkBtn").onclick = async () => {
  show("", "");
  const by = $("lkBy").value, v = $("lkVal").value.trim();
  if (!v) return show("err", "Isi nilai yang dicari.");
  try {
    const body = by === "date" ? { by, date: v } : { by, price: +v };
    const d = await api("/api/lookup", { method: "POST", headers: { "Content-Type": "application/json" }, body: JSON.stringify(body) });
    let detail = "";
    if (d.found && d.by === "date")
      detail = `<div class="msg ok">Ditemukan: <b>${d.record.date}</b>, harga penutupan <b>${d.record.close}</b> (indeks ${d.iterative}).</div>`;
    else if (d.found)
      detail = `<div class="msg ok">Harga ${d.query} ditemukan pada <b>${d.matches}</b> hari${d.dates.length ? ", antara lain: " + d.dates.join(", ") : ""}${d.matches > d.dates.length && d.dates.length ? ", …" : ""}.</div>`;
    else
      detail = `<div class="msg err">${d.by === "date" ? "Tanggal" : "Harga"} ${d.query} tidak ditemukan di data.</div>`;
    const range = d.by === "date" ? `${d.first} sampai ${d.last}` : `${d.min} sampai ${d.max}`;
    $("lkOut").innerHTML = `
      <p class="hint">${d.n} baris, diurutkan menaik menurut ${d.by === "date" ? "tanggal" : "harga penutupan"} (${range}).</p>
      <div class="row">
        <div class="metric"><b>${d.iterative}</b><span>Iteratif (indeks)</span></div>
        <div class="metric"><b>${d.recursive}</b><span>Rekursif (indeks)</span></div>
        <div class="metric"><b>${d.steps}</b><span>Langkah (maks. ⌊log₂ ${d.n}⌋ + 1 = ${Math.floor(Math.log2(d.n)) + 1})</span></div>
      </div>
      <div style="margin-top:12px">${detail}</div>`;
  } catch (err) { show("err", err.message); }
};

$("kBtn").onclick = async () => {
  show("", "");
  try {
    const d = await api("/api/kombinatorik", { method: "POST", headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ n: +$("kN").value, r: +$("kR").value }) });
    $("kOut").innerHTML = `<table>
      <tr><th></th><th>Nilai</th><th>Operasi iteratif</th><th>Operasi rekursif</th></tr>
      <tr><td>${d.n}!</td><td>${d.fact.value}</td><td>${d.fact.iterOps}</td><td>${d.fact.recOps}</td></tr>
      <tr><td>C(${d.n}, ${d.r}) = ${d.n}!/(${d.r}!·${d.nr}!)</td><td>${d.comb.value}</td><td>${d.comb.iterOps}</td><td>${d.comb.recOps}</td></tr>
      </table><p class="hint">Rumus: n + r + (n−r) = ${d.n} + ${d.r} + ${d.nr} = ${d.comb.twoN} = 2n.
      Nilai kombinasi dan jumlah operasi adalah dua hal berbeda.${d.r === 0 || d.r === d.n ? " Pada r = 0 atau r = n, rekursif menghitung 0! sebagai 1 pemanggilan (kasus dasar), jadi 2n + 1." : ""}</p>`;
  } catch (err) { show("err", err.message); }
};