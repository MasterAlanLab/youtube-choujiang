export interface Award {
  name: string;
  prize: string;
  quantity: number;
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
  awards: Award[];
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
  comment: string;
  commentPublishedAt: number;
}
export interface Win extends PublicWinner {
  id: string;
  eventId?: string;
  slug: string;
  event: string;
  zone: string;
  claimBy: number;
  status: "published" | "unpublished";
  commentUrl?: string;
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
  prizeEmail: string;
  prizeTelegram: string;
}
export interface Session {
  id: string;
  email: string;
  admin: boolean;
  name: string;
  avatar: string;
}
