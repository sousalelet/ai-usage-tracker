import { DatePipe, DecimalPipe } from '@angular/common';
import { HttpErrorResponse } from '@angular/common/http';
import { Component, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { EMPTY, Subject, catchError, forkJoin, map, of, switchMap, takeUntil } from 'rxjs';
import { Summary, Tool, UNITS, UsageEvent } from './usage/usage.models';
import { UsageService } from './usage/usage.service';

type Status = 'idle' | 'loading' | 'ready' | 'empty' | 'error';

@Component({
  selector: 'app-root',
  imports: [DatePipe, DecimalPipe],
  templateUrl: './app.html',
})
export class App {
  private readonly usage = inject(UsageService);
  private readonly search$ = new Subject<{ developerId: string; month: string }>();
  private developerId = '';

  readonly tools: Tool[] = ['devin', 'copilot', 'bedrock'];
  readonly units = UNITS;
  readonly currentMonth = new Date().toISOString().slice(0, 7);

  readonly status = signal<Status>('idle');
  readonly summary = signal<Summary | null>(null);
  readonly events = signal<UsageEvent[]>([]);
  readonly nextToken = signal<string | undefined>(undefined);
  readonly loadingMore = signal(false);
  readonly moreFailed = signal(false);

  constructor() {
    // switchMap cancela a busca anterior: resposta antiga nunca sobrescreve a nova.
    this.search$
      .pipe(
        switchMap(({ developerId, month }) =>
          forkJoin({
            summary: this.usage.summary(developerId, month),
            page: this.usage.events(developerId),
          }).pipe(
            map((data) => ({ data, status: 'ready' as Status })),
            catchError((err: HttpErrorResponse) =>
              of({ data: null, status: (err.status === 404 ? 'empty' : 'error') as Status }),
            ),
          ),
        ),
        takeUntilDestroyed(),
      )
      .subscribe(({ data, status }) => {
        this.summary.set(data?.summary ?? null);
        this.events.set(data?.page.items ?? []);
        this.nextToken.set(data?.page.next_token);
        this.status.set(status);
      });
  }

  search(developerId: string, month: string): void {
    this.developerId = developerId.trim();
    if (!this.developerId) return;
    this.status.set('loading');
    this.loadingMore.set(false);
    this.moreFailed.set(false);
    this.search$.next({ developerId: this.developerId, month: month || this.currentMonth });
  }

  loadMore(): void {
    this.loadingMore.set(true);
    this.moreFailed.set(false);
    this.usage
      .events(this.developerId, this.nextToken())
      .pipe(
        takeUntil(this.search$), // nova busca descarta esta página
        catchError(() => {
          this.moreFailed.set(true);
          this.loadingMore.set(false);
          return EMPTY;
        }),
      )
      .subscribe((page) => {
        this.events.update((current) => [...current, ...page.items]);
        this.nextToken.set(page.next_token);
        this.loadingMore.set(false);
      });
  }
}
