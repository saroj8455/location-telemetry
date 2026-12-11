// Real-time contract shared with backend/internal/hub (event names) and
// backend/internal/models (payload shapes).

export interface ChatMessage {
  id: string;
  roomId: string;
  senderId: string;
  senderName: string;
  content: string;
  timestamp: string;
}

/** A stored GPS fix as returned by the API / broadcast over the socket. */
export interface DeviceLocation {
  id?: string;
  deviceId: string;
  userId: string;
  username: string;
  latitude: number;
  longitude: number;
  accuracy: number;
  speed?: number;
  heading?: number;
  source: 'ws' | 'http';
  timestamp: string;
}

/** What the client sends (LOCATION_UPDATE payload / POST /api/location/ping body). */
export interface LocationInput {
  deviceId: string;
  latitude: number;
  longitude: number;
  accuracy: number;
  speed?: number;
  heading?: number;
  timestamp?: string;
}

/** Every WebSocket frame: { type, payload }. Discriminated union → type-safe switch. */
export type WsEvent =
  | { type: 'CHAT_MESSAGE'; payload: ChatMessage | { roomId: string; content: string } }
  | { type: 'LOCATION_UPDATE'; payload: DeviceLocation | LocationInput }
  | { type: 'JOIN_ROOM' | 'LEAVE_ROOM'; payload: { roomId: string } }
  | { type: 'WATCH_LOCATIONS'; payload: { enabled: boolean } }
  | { type: 'WELCOME'; payload: { userId: string; username: string } }
  | { type: 'ERROR'; payload: { message: string } };

export type WsEventType = WsEvent['type'];

export type SocketStatus = 'disconnected' | 'connecting' | 'connected';
