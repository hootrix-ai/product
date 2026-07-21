import type { StaticImageData } from "next/image";

import feishuGroupQr from "@/public/qrcode/feishu-group.png";
import weixinGroupQr from "@/public/qrcode/weixin-group.png";

export const COMMUNITY_QR_ITEMS = [
  { src: feishuGroupQr, labelKey: "communityFeishu" as const },
  { src: weixinGroupQr, labelKey: "communityWeixin" as const },
] as const satisfies { src: StaticImageData; labelKey: "communityFeishu" | "communityWeixin" }[];

export type CommunityQrLabelKey = (typeof COMMUNITY_QR_ITEMS)[number]["labelKey"];
