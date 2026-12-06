// Вебклієнт ArtRegistry: окремий Read-Only провайдер (JsonRpcProvider → Geth)
// і Wallet/Signer провайдер (BrowserProvider → MetaMask, EIP-1193) для транзакцій.
"use strict";

const ABI = [
  "function artworksCount() view returns (uint256)",
  "function registryNumberExists(string) view returns (bool)",
  "function getArtwork(uint256 _id) view returns (tuple(uint256 id, string registryNumber, string title, string artist, address owner, uint8 status, uint256 updatedAt))",
  "function registerArtwork(string _registryNumber, string _title, string _artist) returns (uint256)",
  "function updateArtworkStatus(uint256 _id, uint8 _newStatus)",
  "function transferOwnership(uint256 _id, address _newOwner)",
  "event ArtworkRegistered(uint256 indexed id, string registryNumber, string title, address indexed owner)",
  "event ArtworkStatusUpdated(uint256 indexed id, uint8 oldStatus, uint8 newStatus, address indexed updatedBy)",
  "event OwnershipTransferred(uint256 indexed id, address indexed previousOwner, address indexed newOwner)",
];
const STATUS = ["Підтверджено (Active)", "Експертиза / реставрація (InMaintenance)", "Вибув з обліку (Decommissioned)"];

let readProvider = null;   // Read-Only: читання без гаманця і без газу
let readContract = null;
let signer = null;         // Signer: підпис транзакцій у MetaMask
let writeContract = null;
let account = null;

const $ = (id) => document.getElementById(id);
const short = (a) => a.slice(0, 6) + "…" + a.slice(-4);

function msg(text, cls = "") { const m = $("msg"); m.textContent = text; m.className = cls; }
function logLine(text) {
  const d = document.createElement("div");
  d.textContent = `[${new Date().toLocaleTimeString()}] ${text}`;   // textContent — захист від XSS
  $("log").prepend(d);
}

// ---------- 1. Read-Only RPC-провайдер ----------
async function connectRpc() {
  try {
    const url = $("rpcUrl").value.trim();
    const addr = $("contractAddr").value.trim();
    if (!ethers.isAddress(addr)) throw new Error("Некоректна адреса контракту");
    readProvider = new ethers.JsonRpcProvider(url);
    const code = await readProvider.getCode(addr);
    if (code === "0x") throw new Error("За цією адресою немає контракту");
    readContract = new ethers.Contract(addr, ABI, readProvider);
    msg("RPC підключено. Читання працює без гаманця.", "okc");
    subscribeEvents();
    await refresh();
  } catch (e) { msg("Помилка RPC: " + e.message, "err"); }
}

// ---------- 2. Wallet/Signer провайдер (MetaMask) ----------
async function connectWallet() {
  try {
    if (!window.ethereum) throw new Error("MetaMask не знайдено");
    if (!readContract) await connectRpc();
    await window.ethereum.request({ method: "eth_requestAccounts" });
    const rpcNet = await readProvider.getNetwork();
    const wantHex = "0x" + rpcNet.chainId.toString(16);           // 1337 -> 0x539
    const curHex = await window.ethereum.request({ method: "eth_chainId" });
    if (curHex.toLowerCase() !== wantHex) {
      // MetaMask зберігає мережу окремо для кожного сайту — просимо перемкнути
      msg("Підтвердіть у MetaMask перемикання на мережу Private Geth Lab…");
      try {
        await window.ethereum.request({ method: "wallet_switchEthereumChain", params: [{ chainId: wantHex }] });
      } catch (e) {
        if (e.code === 4902 || /Unrecognized chain/i.test(e.message || "")) {
          await window.ethereum.request({
            method: "wallet_addEthereumChain",
            params: [{ chainId: wantHex, chainName: "Private Geth Lab",
                       nativeCurrency: { name: "Ether", symbol: "ETH", decimals: 18 },
                       rpcUrls: [$("rpcUrl").value.trim()] }],
          });
        } else throw e;
      }
    }
    const browserProvider = new ethers.BrowserProvider(window.ethereum);   // створюємо після перемикання
    const net = await browserProvider.getNetwork();
    if (net.chainId !== rpcNet.chainId)
      throw new Error(`MetaMask у мережі ${net.chainId}, а вузол — ${rpcNet.chainId}`);
    signer = await browserProvider.getSigner();
    account = await signer.getAddress();
    writeContract = new ethers.Contract(await readContract.getAddress(), ABI, signer);
    $("walletBadge").textContent = "MetaMask: " + short(account);
    $("walletBadge").classList.add("on");
    $("account").textContent = account;
    $("btnRegister").disabled = false;
    window.ethereum.on?.("accountsChanged", () => location.reload());
    window.ethereum.on?.("chainChanged", () => location.reload());
    msg("Гаманець підключено — можна виконувати транзакції.", "okc");
    await refresh();
  } catch (e) { msg("Помилка гаманця: " + e.message, "err"); }
}

// ---------- 3. Читання глобального стану ----------
async function refresh() {
  if (!readContract) return;
  const addr = await readContract.getAddress();
  const [net, block, count, raw] = await Promise.all([
    readProvider.getNetwork(),
    readProvider.getBlockNumber(),
    readContract.artworksCount(),                       // eth_call
    readProvider.getStorage(addr, 0),                   // eth_getStorageAt(slot 0)
  ]);
  $("chainId").textContent = net.chainId.toString();
  $("blockNum").textContent = block.toString();
  $("count").textContent = count.toString();
  $("slot0").textContent = `${raw} = ${BigInt(raw).toString()}`;
  $("rows").textContent = count.toString();

  const tbody = $("tbody");
  tbody.replaceChildren();
  for (let i = 1n; i <= count; i++) {
    const a = await readContract.getArtwork(i);
    const tr = document.createElement("tr");
    const cell = (t, cls) => { const td = document.createElement("td"); td.textContent = t; if (cls) td.className = cls; tr.append(td); return td; };
    cell(a.id.toString());
    cell(a.registryNumber, "mono");
    cell(a.title);
    cell(a.artist);
    cell(short(a.owner) + (account && a.owner.toLowerCase() === account.toLowerCase() ? " (ви)" : ""), "mono");
    const st = Number(a.status);
    const stTd = cell("");
    const badge = document.createElement("span");
    badge.className = "st st" + st; badge.textContent = STATUS[st];
    stTd.append(badge);

    const act = cell("");
    const mine = account && a.owner.toLowerCase() === account.toLowerCase();
    if (mine && st !== 2) {
      const b1 = document.createElement("button");
      b1.className = "ghost";
      b1.textContent = st === 0 ? "→ Експертиза" : "→ Вибув з обліку";
      b1.onclick = () => changeStatus(a.id, st + 1);
      act.append(b1);
      if (st === 0) {
        const b2 = document.createElement("button");
        b2.className = "ghost"; b2.style.marginLeft = "6px";
        b2.textContent = "Передати право";
        b2.onclick = () => transfer(a.id);
        act.append(b2);
      }
    } else act.textContent = st === 2 ? "остаточний статус" : (account ? "не ваш об’єкт" : "підключіть гаманець");
    tbody.append(tr);
  }
  await loadHistory();
}

// ---------- 4. Операції, що змінюють стан (Signer) ----------
async function send(label, txPromise) {
  try {
    msg(`${label}: підтвердіть транзакцію в MetaMask…`);
    const tx = await txPromise;
    msg(`${label}: відправлено ${short(tx.hash)}, очікуємо включення в блок…`);
    const rc = await tx.wait();
    msg(`${label}: підтверджено в блоці #${rc.blockNumber}, газ ${rc.gasUsed}`, "okc");
    await refresh();
  } catch (e) {
    msg(`${label}: ${e.reason || e.shortMessage || e.message}`, "err");
  }
}

async function register() {
  const num = $("regNum").value.trim(), title = $("regTitle").value.trim(), artist = $("regArtist").value.trim();
  if (!num || !title) return msg("Вкажіть номер і назву твору", "err");
  if (await readContract.registryNumberExists(num)) return msg(`Номер ${num} уже зареєстровано`, "err");
  await send("Реєстрація", writeContract.registerArtwork(num, title, artist));
}
const changeStatus = (id, s) => send("Зміна статусу", writeContract.updateArtworkStatus(id, s));
async function transfer(id) {
  const to = prompt("Адреса нового власника (0x...)");
  if (!to) return;
  if (!ethers.isAddress(to)) return msg("Некоректна адреса", "err");
  await send("Передача права власності", writeContract.transferOwnership(id, to));
}

// ---------- 5. Події: історія (eth_getLogs) + підписка ----------
async function loadHistory() {
  const [reg, st, tr] = await Promise.all([
    readContract.queryFilter("ArtworkRegistered", 0),
    readContract.queryFilter("ArtworkStatusUpdated", 0),
    readContract.queryFilter("OwnershipTransferred", 0),
  ]);
  const all = [
    ...reg.map((e) => [e.blockNumber, `ArtworkRegistered  #${e.args.id} ${e.args.registryNumber} «${e.args.title}» власник ${short(e.args.owner)}`]),
    ...st.map((e) => [e.blockNumber, `ArtworkStatusUpdated #${e.args.id} ${STATUS[Number(e.args.oldStatus)]} → ${STATUS[Number(e.args.newStatus)]}`]),
    ...tr.map((e) => [e.blockNumber, `OwnershipTransferred #${e.args.id} ${short(e.args.previousOwner)} → ${short(e.args.newOwner)}`]),
  ].sort((a, b) => a[0] - b[0]);
  const box = $("log");
  box.replaceChildren();
  for (const [bn, t] of all) {
    const d = document.createElement("div");
    d.textContent = `блок ${bn}: ${t}`;
    box.prepend(d);
  }
}

let subscribed = false;
function subscribeEvents() {
  if (subscribed) return;
  subscribed = true;
  readProvider.pollingInterval = 2000;
  // динамічне оновлення інтерфейсу на основі подій
  readContract.on("ArtworkRegistered", () => refresh());
  readContract.on("ArtworkStatusUpdated", () => refresh());
  readContract.on("OwnershipTransferred", () => refresh());
  readProvider.on("block", (n) => { $("blockNum").textContent = n.toString(); });
}

// ---------- ініціалізація ----------
window.addEventListener("DOMContentLoaded", () => {
  const cfg = window.APP_CONFIG || {};
  if (cfg.rpcUrl) $("rpcUrl").value = cfg.rpcUrl;
  if (cfg.contractAddress) $("contractAddr").value = cfg.contractAddress;
  $("btnRpc").onclick = connectRpc;
  $("btnWallet").onclick = connectWallet;
  $("btnRefresh").onclick = () => refresh().catch((e) => msg(e.message, "err"));
  $("btnRegister").onclick = register;
  if (cfg.contractAddress) connectRpc();
});
