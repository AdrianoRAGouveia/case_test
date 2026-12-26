import { HttpClient, HttpParams } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { EventPage, Summary } from '../models/usage.model';

@Injectable({ providedIn: 'root' })
export class UsageService {
  private readonly http = inject(HttpClient);

  getSummary(developerId: string, month: string): Observable<Summary> {
    const params = new HttpParams().set('month', month);
    return this.http.get<Summary>(`${this.base(developerId)}/summary`, { params });
  }

  getEvents(developerId: string, nextToken?: string): Observable<EventPage> {
    let params = new HttpParams().set('limit', 10);
    if (nextToken) {
      params = params.set('next_token', nextToken);
    }
    return this.http.get<EventPage>(`${this.base(developerId)}/events`, { params });
  }

  private base(developerId: string): string {
    return `/api/developers/${encodeURIComponent(developerId)}`;
  }
}
