export type PlayerRole = "player" | "moderator" | "admin";

export interface ApiErrorPayload {
  code: string;
  message: string;
  details?: unknown;
}

export interface ApiEnvelope<T> {
  success: boolean;
  data: T;
  message: string;
  error?: ApiErrorPayload | null;
}

export interface Player {
  player_id: string;
  email: string;
  nickname: string;
  display_name: string;
  bio: string | null;
  role: PlayerRole;
  exp: number;
  tobycoin: number;
  avatar_path: string;
}

export interface AuthResponse {
  token: string;
  player: Player;
}

export interface GuestAuthResponse {
  token: string;
  guest: {
    guest_id: string;
    nickname: string;
    display_name: string;
    role: "guest";
  };
}

export interface Category {
  category_id: number;
  name_category: string;
  category_desc: string | null;
  category_slug: string;
}

export interface GameSummary {
  game_id: number;
  name: string;
  name_slug: string;
  description: string;
  thumbnail_slug: string;
  bundle_url?: string | null;
  is_active: boolean;
}

export interface GameDetail extends GameSummary {
  categories: Category[];
}

export interface GameProfile {
  profile_id: string;
  game_id: number;
  highest_score: number;
  matches_played: number;
  game_data: Record<string, unknown>;
  updated_at: string;
}

export interface MatchRecord {
  match_id: string;
  game_id: number;
  game_mode: string;
  score_obtained: number;
  xp_earned: number;
  tobycoins_earned: number;
  played_at: string;
}

export interface RecordScoreResponse {
  persisted: boolean;
  match_id?: string;
  game_slug: string;
  game_mode: string;
  score: number;
  xp_earned: number;
  tobycoins_earned: number;
  total_exp?: number;
  total_tobycoin?: number;
  highest_score?: number;
  matches_played?: number;
}

export interface MatchSessionResponse {
  session_id: string;
  match_token: string;
  game_slug: string;
  game_mode: string;
  issued_at: string;
  expires_at: string;
}

export interface RankingEntry {
  rank: number;
  player_id: string;
  nickname: string;
  display_name: string;
  avatar_path: string;
  score: number;
}

export interface StoreItem {
  item_id: string;
  game_id: number | null;
  item_name: string;
  desc_item: string;
  price: number;
  metadata: Record<string, unknown>;
  categoria_slug: string;
}

export interface InventoryItem {
  inventory_id: string;
  item_id: string;
  item_name: string;
  desc_item: string;
  categoria_slug: string;
  metadata: Record<string, unknown>;
  is_equiped: boolean;
}

export interface PurchaseResponse {
  inventory_id: string;
  item_id: string;
  item_name: string;
  remaining_tobycoin: number;
}

export interface EquipResponse {
  inventory_id: string;
  item_id: string;
  is_equiped: boolean;
  avatar_path?: string;
}

export interface Review {
  review_id: string;
  player_id: string;
  display_name: string;
  avatar_path: string;
  rating: number;
  comment: string;
  created_at: string;
}

export interface GameReviewsResponse {
  average_rating: number;
  total_count: number;
  reviews: Review[];
}

export interface AdminPlayer {
  player_id: string;
  nickname: string;
  display_name: string;
  role: PlayerRole;
}

export interface AdminPlayersResponse {
  players: AdminPlayer[];
  total_count: number;
  limit: number;
  offset: number;
}

export interface AdminReview {
  review_id: string;
  player_id: string;
  game_id: number;
  game_name: string;
  game_slug: string;
  display_name: string;
  nickname: string;
  avatar_path: string;
  rating: number;
  comment: string | null;
  created_at: string;
}

export interface AdminReviewsResponse {
  reviews: AdminReview[];
  total_count: number;
  limit: number;
  offset: number;
}

export type ReportStatus = "pending" | "in_review" | "reviewed" | "resolved" | "dismissed";

export interface Report {
  report_id: string;
  player_id: string;
  game_id: number | null;
  description: string;
  status: ReportStatus;
  created_at: string;
}
