export interface AwardInput {
  prizeId: string;
  name: string;
  quantity: number;
}
export interface Award extends AwardInput {
  prizeName: string;
  image: string;
  summary: string;
  description: string;
  valueLabel: string;
}
export interface Rules {
  replies: boolean;
  excludeOwner: boolean;
  excludedChannels: string[] | null;
  keyword: string;
  multiple: boolean;
  history: boolean;
  historyEvent: string;
  historyFrom: number;
  historyTo: number;
}
export interface EventInput {
  slug: string;
  title: string;
  organizer: string;
  cover: string;
  summary: string;
  description: string;
  rules: string;
  video: string;
  zone: string;
  start: number;
  end: number;
  drawAt: number;
  claimBy: number;
  visible: boolean;
  config: Rules;
  awards: AwardInput[];
}
export type Event = Omit<EventInput, "visible" | "config" | "awards"> & {
  id?: string;
  now: number;
  status: string;
  slots: number;
  videoTitle: string;
  videoImage: string;
  awards: Award[];
  winners?: PublicWinner[];
};
export interface AdminEvent extends Event {
  id: string;
  visible: boolean;
  config: Rules;
  syncState: string;
  syncError: string;
  syncAt: number;
  syncCount: number;
  eligible: number;
  digest?: string;
}
export interface PublicWinner {
  name: string;
  award: string;
  prize: string;
  drawnAt: number;
  status: string;
  comment: string;
  commentPublishedAt: number;
}
export interface Win extends PublicWinner {
  id: string;
  eventId?: string;
  slug: string;
  event: string;
  kind: string;
  image: string;
  zone: string;
  claimBy: number;
  claimedAt: number;
  commentUrl?: string;
  notifiedAt?: number;
}
export interface Content {
  kind: string;
  value?: string;
  instructions: string;
  expiry: number;
}
export interface Prize {
  id: string;
  name: string;
  image: string;
  summary: string;
  description: string;
  valueLabel: string;
  kind: string;
  instructions: string;
  expiry: number;
  hasContent: boolean;
  enabled: boolean;
}
export interface Stock {
  id: string;
  prizeId: string;
  fingerprint: string;
  expiry: number;
  status: string;
}
export interface Comment {
  id: string;
  author: string;
  body: string;
  publishedAt: number;
  exclusion: string;
}
export interface Audit {
  actor: string;
  action: string;
  subject: string;
  at: number;
}
export interface Settings {
  name: string;
  organizer?: string;
  operator: string;
  contact: string;
  privacy: string;
  youtube: boolean;
  oauth: boolean;
}
export interface Session {
  id: string;
  email: string;
  admin: boolean;
  name: string;
  avatar: string;
}
