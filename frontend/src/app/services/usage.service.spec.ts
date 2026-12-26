import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { UsageService } from './usage.service';

describe('UsageService', () => {
  let service: UsageService;
  let http: HttpTestingController;

  beforeEach(() => {
    TestBed.configureTestingModule({ providers: [provideHttpClient(), provideHttpClientTesting()] });
    service = TestBed.inject(UsageService);
    http = TestBed.inject(HttpTestingController);
  });

  afterEach(() => http.verify());

  it('consulta o resumo do mês informado', () => {
    service.getSummary('dev-123', '2026-12').subscribe();
    const req = http.expectOne('/api/developers/dev-123/summary?month=2026-12');
    expect(req.request.method).toBe('GET');
    req.flush({});
  });

  it('envia o next_token ao pedir a próxima página', () => {
    service.getEvents('dev 1', 'abc').subscribe();
    const req = http.expectOne('/api/developers/dev%201/events?limit=10&next_token=abc');
    expect(req.request.method).toBe('GET');
    req.flush({ items: [] });
  });
});
