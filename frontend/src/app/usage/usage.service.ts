import { HttpClient, HttpParams } from '@angular/common/http';
import { Injectable, inject } from '@angular/core';
import { Observable } from 'rxjs';
import { EventPage, Summary } from './usage.models';

@Injectable({ providedIn: 'root' })
export class UsageService {
  private readonly http = inject(HttpClient);

  summary(developerId: string, month: string): Observable<Summary> {
    return this.http.get<Summary>(this.url(developerId, 'summary'), { params: { month } });
  }

  events(developerId: string, nextToken?: string): Observable<EventPage> {
    let params = new HttpParams().set('limit', 10);
    if (nextToken) params = params.set('next_token', nextToken);
    return this.http.get<EventPage>(this.url(developerId, 'events'), { params });
  }

  // "/api" é redirecionado para a API pelo nginx (Docker) ou pelo proxy do ng serve.
  private url(developerId: string, resource: string): string {
    return `/api/developers/${encodeURIComponent(developerId)}/${resource}`;
  }
}
