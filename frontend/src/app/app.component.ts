import { CurrencyPipe, DatePipe, DecimalPipe } from '@angular/common';
import { HttpErrorResponse } from '@angular/common/http';
import { Component, DestroyRef, computed, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { FormsModule } from '@angular/forms';
import { EMPTY, Observable, Subject, catchError, forkJoin, switchMap, tap } from 'rxjs';
import { Summary, Tool, ToolUsage, UsageEvent } from './models/usage.model';
import { UsageService } from './services/usage.service';

type Status = 'idle' | 'loading' | 'error' | 'empty' | 'ready';

interface Search {
  developerId: string;
  month: string;
}

@Component({
  selector: 'app-root',
  imports: [FormsModule, CurrencyPipe, DatePipe, DecimalPipe],
  templateUrl: './app.component.html',
  styleUrl: './app.component.css',
})
export class AppComponent {
  private readonly usage = inject(UsageService);
  private readonly destroyRef = inject(DestroyRef);
  private readonly search$ = new Subject<Search>();

  developerId = '';
  // A API agrupa os meses em UTC, por isso o mês inicial também é calculado em UTC.
  month = new Date().toISOString().slice(0, 7);

  readonly status = signal<Status>('idle');
  readonly errorMessage = signal('');
  readonly summary = signal<Summary | null>(null);
  readonly events = signal<UsageEvent[]>([]);
  readonly nextToken = signal<string | undefined>(undefined);
  readonly loadingMore = signal(false);
  readonly loadMoreError = signal('');

  readonly tools = computed(() =>
    Object.entries(this.summary()?.by_tool ?? {}).map(([name, data]) => ({
      name: name as Tool,
      ...(data as ToolUsage),
    })),
  );

  private searched = '';

  constructor() {
    // switchMap cancela a busca anterior, evitando que uma resposta atrasada sobrescreva a nova.
    this.search$
      .pipe(
        tap(() => {
          this.status.set('loading');
          this.loadingMore.set(false);
          this.loadMoreError.set('');
        }),
        switchMap((search) => this.load(search)),
        takeUntilDestroyed(),
      )
      .subscribe(({ summary, page }) => {
        this.summary.set(summary);
        this.events.set(page.items);
        this.nextToken.set(page.next_token);
        this.status.set('ready');
      });
  }

  onSubmit(): void {
    const developerId = this.developerId.trim();
    if (!developerId || !this.month) {
      return;
    }
    this.searched = developerId;
    this.search$.next({ developerId, month: this.month });
  }

  loadMore(): void {
    const token = this.nextToken();
    if (!token || this.loadingMore()) {
      return;
    }
    const developerId = this.searched;
    this.loadingMore.set(true);
    this.loadMoreError.set('');
    this.usage
      .getEvents(developerId, token)
      .pipe(takeUntilDestroyed(this.destroyRef))
      .subscribe({
        next: (page) => {
          // Ignora a resposta se outra busca foi feita nesse meio tempo.
          if (developerId !== this.searched || token !== this.nextToken()) {
            return;
          }
          this.events.update((current) => [...current, ...page.items]);
          this.nextToken.set(page.next_token);
          this.loadingMore.set(false);
        },
        error: () => {
          this.loadMoreError.set('Não foi possível carregar mais eventos.');
          this.loadingMore.set(false);
        },
      });
  }

  private load({ developerId, month }: Search) {
    return forkJoin({
      summary: this.usage.getSummary(developerId, month),
      page: this.usage.getEvents(developerId),
    }).pipe(catchError((error: HttpErrorResponse) => this.handleError(error)));
  }

  private handleError(error: HttpErrorResponse): Observable<never> {
    if (error.status === 404) {
      this.status.set('empty');
      return EMPTY;
    }
    this.errorMessage.set(
      error.error?.errors?.[0]?.message ?? 'Não foi possível consultar a API. Tente novamente.',
    );
    this.status.set('error');
    return EMPTY;
  }
}
