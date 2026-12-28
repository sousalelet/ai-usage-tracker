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

  it('pede o resumo do mês com o developer codificado na URL', () => {
    service.summary('dev 1', '2026-12').subscribe();
    http.expectOne('/api/developers/dev%201/summary?month=2026-12').flush({});
  });

  it('envia o next_token ao carregar mais eventos', () => {
    service.events('dev-123', 'abc').subscribe();
    http.expectOne('/api/developers/dev-123/events?limit=10&next_token=abc').flush({ items: [] });
  });
});
