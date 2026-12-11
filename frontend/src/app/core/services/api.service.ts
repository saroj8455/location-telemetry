import { Injectable, inject } from '@angular/core';
import { HttpClient, HttpParams } from '@angular/common/http';
import { Observable } from 'rxjs';

import { API_BASE } from '../config/api.config';
import { ApiSummary, HelloResponse } from '../models/api-summary.model';
import { ChatMessage, DeviceLocation, LocationInput } from '../models/realtime.model';

// Single place that knows backend REST URLs. Components never call HttpClient directly.
@Injectable({ providedIn: 'root' })
export class ApiService {
  private readonly http = inject(HttpClient);

  getHello(): Observable<HelloResponse> {
    return this.http.get<HelloResponse>(`${API_BASE}/hello`);
  }

  getSummary(): Observable<ApiSummary> {
    return this.http.get<ApiSummary>(`${API_BASE}/summary`);
  }

  // ---- chat ----
  getRooms(): Observable<string[]> {
    return this.http.get<string[]>(`${API_BASE}/rooms`);
  }

  getMessages(roomId: string, limit = 50, before?: string): Observable<ChatMessage[]> {
    let params = new HttpParams().set('limit', limit);
    if (before) params = params.set('before', before);
    return this.http.get<ChatMessage[]>(`${API_BASE}/messages/${encodeURIComponent(roomId)}`, { params });
  }

  // ---- locations ----
  getLatestLocations(sinceMinutes = 1440): Observable<DeviceLocation[]> {
    return this.http.get<DeviceLocation[]>(`${API_BASE}/locations/latest`, { params: { sinceMinutes } });
  }

  pingLocation(input: LocationInput): Observable<DeviceLocation> {
    return this.http.post<DeviceLocation>(`${API_BASE}/location/ping`, input);
  }
}
