import { Injectable, inject } from '@angular/core';
import { HttpClient } from '@angular/common/http';
import { Observable } from 'rxjs';

import { environment } from '../../../environments/environment';
import { ApiSummary, HelloResponse } from '../models/api-summary.model';

// Single place that knows backend URLs. Components never call HttpClient directly.
@Injectable({ providedIn: 'root' })
export class ApiService {
  private readonly http = inject(HttpClient);
  private readonly baseUrl = environment.apiBaseUrl;

  getHello(): Observable<HelloResponse> {
    return this.http.get<HelloResponse>(`${this.baseUrl}/hello`);
  }

  getSummary(): Observable<ApiSummary> {
    return this.http.get<ApiSummary>(`${this.baseUrl}/summary`);
  }
}
