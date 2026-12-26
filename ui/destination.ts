/** The platforms a program can go to with a key. The others give their own address: «Otro servidor». */
export const PLATFORMS = [
  { id: "youtube", name: "YouTube", url: "rtmps://a.rtmps.youtube.com:443/live2", host: /(^|\.)youtube\.com$/, where: "En YouTube Studio: Crear, Emitir en directo, «Clave de emisión»." },
  { id: "facebook", name: "Facebook", url: "rtmps://live-api-s.facebook.com:443/rtmp", host: /(^|\.)facebook\.com$/, where: "En Facebook: Video en vivo, Software de streaming, «Clave de transmisión»." },
  { id: "twitch", name: "Twitch", url: "rtmp://live.twitch.tv/app", host: /(^|\.)twitch\.tv$/, where: "En Twitch: Panel de control, Configuración, Stream, «Clave principal»." },
  { id: "other", name: "Otro servidor", url: "", host: /^$/, where: "" },
] as const;
export type PlatformId = (typeof PLATFORMS)[number]["id"];

export interface Place { platform: PlatformId; url: string; key: string }

const rtmp = (url: string) => /^rtmps?:\/\//i.test(url.trim());
const hostOf = (address: string) => /^[a-z]+:\/\/(?:[^/@]*@)?([^/:?]+)/i.exec(address.trim())?.[1]?.toLowerCase() ?? "";

/** What an address is made of. The key of RTMP is its last part. */
export function placeOf(address: string): Place {
  const a = address.trim();
  const platform = PLATFORMS.find((p) => p.host.test(hostOf(a) || "-"))?.id ?? "other";
  const at = a.lastIndexOf("/");
  return rtmp(a) && at > 0 ? { platform, url: a.slice(0, at), key: a.slice(at + 1) } : { platform, url: a, key: "" };
}

/** The whole address, or why it cannot be. `old` is the one that was there: its key is kept while the server is the same. */
export function addressOf(p: Place, old: string): { address: string } | { wrong: string } {
  const url = (p.platform === "other" ? p.url : PLATFORMS.find((x) => x.id === p.platform)?.url ?? "").trim();
  const before = placeOf(old);
  const same = p.platform === "other" ? before.url === url : before.platform === p.platform;
  const key = p.key.trim() || (same ? before.key : "");
  if (!url) return { wrong: "Escribe la dirección." };
  if (!rtmp(url)) return { address: url };
  if (key) return { address: `${same ? before.url : url.replace(/\/+$/, "")}/${key}` };
  if (p.platform !== "other") return { wrong: "Pega la clave de transmisión." };
  return before.key ? { wrong: "La dirección es otra: escribe también su clave." } : { address: url };
}

/** An address as it can be shown: without its key or its password. */
export function shown(address: string): { name: string; where: string } {
  const p = placeOf(address);
  const kind = /^([a-z]+):/i.exec(address.trim())?.[1]?.toUpperCase() ?? "";
  return p.platform === "other" ? { name: hostOf(address), where: `Por ${kind === "HTTPS" || kind === "HTTP" ? "HLS" : kind}` } : { name: PLATFORMS.find((x) => x.id === p.platform)?.name ?? "", where: "Con clave guardada" };
}
