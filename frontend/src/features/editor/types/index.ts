export interface Collaborator {
  id: string;
  user_id: string;
  username: string;
  email: string;
  avatar_url?: string;
  role: 'owner' | 'editor' | 'viewer';
  joined_at: string;
}

export interface Session {
  id: string;
  name: string;
  owner_id: string;
  description: string;
  is_public: boolean;
  created_at: string;
  updated_at: string;
}

export interface File {
  id: string;
  session_id: string;
  name: string;
  language: string;
  content: string;
  created_at: string;
  updated_at: string;
}

export interface CompileResponse {
  success: boolean;
  output: string;
  error?: string;
  time: number;
}

export interface PresenceUser {
  user_id: string;
  username: string;
}

export interface SessionPresence {
  connected_count: number;
  users: PresenceUser[];
}

export interface RemoteCursor {
  participantId: string;
  username: string;
  line: number;
  column: number;
}

export interface ChatMessage {
  id: string;
  userId: string;
  username: string;
  text: string;
  timestamp: string;
  own: boolean;
}

export interface WSMessage {
  type: string;
  session_id: string;
  file_id?: string;
  client_id?: string;
  user_id: string;
  username: string;
  data: unknown;
  timestamp: string;
}
