import { HttpErrorResponse } from '@angular/common/http';
import { TestBed } from '@angular/core/testing';
import { of, throwError } from 'rxjs';
import { AppComponent } from './app.component';
import { UsageService } from './services/usage.service';

describe('AppComponent', () => {
  let usage: jasmine.SpyObj<UsageService>;

  beforeEach(() => {
    usage = jasmine.createSpyObj<UsageService>('UsageService', ['getSummary', 'getEvents']);
    TestBed.configureTestingModule({
      imports: [AppComponent],
      providers: [{ provide: UsageService, useValue: usage }],
    });
  });

  function search(): HTMLElement {
    const fixture = TestBed.createComponent(AppComponent);
    fixture.componentInstance.developerId = 'dev-name';
    fixture.componentInstance.onSubmit();
    fixture.detectChanges();
    return fixture.nativeElement;
  }

  it('mostra o custo total e os eventos', () => {
    usage.getSummary.and.returnValue(
      of({
        developer_id: 'dev-name',
        month: '2026-12',
        total_cost_usd: 182.4,
        total_events: 1,
        by_tool: { devin: { quantity: 2, cost_usd: 182.4, events: 1 } },
        last_activity: '2026-12-15T10:30:00Z',
      }),
    );
    usage.getEvents.and.returnValue(
      of({ items: [{ event_id: '1', tool: 'devin', quantity: 2, cost_usd: 182.4, timestamp: '2026-12-15T10:30:00Z' }] }),
    );
    const text = search().textContent ?? '';
    expect(text).toContain('$182.40');
    expect(text).toMatch(/\d{2}\/\d{2}\/\d{4} \d{2}:\d{2}:\d{2}/);
  });

  it('mostra o estado vazio quando a API responde 404', () => {
    usage.getSummary.and.returnValue(throwError(() => new HttpErrorResponse({ status: 404 })));
    usage.getEvents.and.returnValue(of({ items: [] }));
    expect(search().textContent).toContain('Nenhum evento encontrado');
  });

  it('mostra o estado de erro quando a API falha', () => {
    usage.getSummary.and.returnValue(throwError(() => new HttpErrorResponse({ status: 500 })));
    usage.getEvents.and.returnValue(of({ items: [] }));
    expect(search().querySelector('[role="alert"]')?.textContent).toContain('Não foi possível');
  });
});
