import { expect, test } from "vitest";
import { addressOf, placeOf, shown } from "./destination";

const yt = "rtmps://a.rtmps.youtube.com:443/live2/aaaa-bbbb";

test("a platform is only its key", () => {
  expect(addressOf({ platform: "youtube", url: "", key: " aaaa-bbbb " }, "")).toEqual({ address: yt });
  expect(placeOf(yt)).toEqual({ platform: "youtube", url: "rtmps://a.rtmps.youtube.com:443/live2", key: "aaaa-bbbb" });
  expect(addressOf({ platform: "youtube", url: "", key: "" }, "")).toHaveProperty("wrong");
  expect(addressOf({ platform: "twitch", url: "", key: "" }, yt)).toHaveProperty("wrong"); // the key of another platform is not used
});

test("changing keeps the key only for the same server", () => {
  expect(addressOf({ platform: "youtube", url: "", key: "" }, yt)).toEqual({ address: yt });
  expect(addressOf({ platform: "youtube", url: "", key: "nueva" }, yt)).toEqual({ address: "rtmps://a.rtmps.youtube.com:443/live2/nueva" });
  const own = "rtmp://10.0.0.1/live/uno";
  expect(addressOf({ platform: "other", url: "rtmp://10.0.0.1/live", key: "" }, own)).toEqual({ address: own });
  expect(addressOf({ platform: "other", url: "rtmp://10.0.0.2/live", key: "" }, own)).toHaveProperty("wrong");
  expect(addressOf({ platform: "other", url: "rtmp://10.0.0.2/live/", key: "dos" }, own)).toEqual({ address: "rtmp://10.0.0.2/live/dos" });
});

test("the other addresses go as they are, and are shown without secrets", () => {
  const srt = "srtla://tv.example:5000?streamid=a&passphrase=0123456789";
  expect(addressOf({ platform: "other", url: ` ${srt} `, key: "" }, "")).toEqual({ address: srt });
  expect(addressOf({ platform: "other", url: "rtmp://10.0.0.1/live/uno", key: "" }, "")).toEqual({ address: "rtmp://10.0.0.1/live/uno" });
  expect(addressOf({ platform: "other", url: " ", key: "" }, "")).toHaveProperty("wrong");
  expect(shown(srt)).toEqual({ name: "tv.example", where: "Por SRTLA" });
  expect(shown(yt)).toEqual({ name: "YouTube", where: "Con clave guardada" });
  expect(JSON.stringify([shown(srt), shown("https://u:clave@tv.example/a.m3u8")])).not.toMatch(/0123456789|clave@/);
});
