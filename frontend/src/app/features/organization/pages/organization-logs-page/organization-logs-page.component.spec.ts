import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { TestBed } from '@angular/core/testing';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { API_BASE_URL } from '../../../../core/api/api-base-url';
import { OrganizationLogsPageComponent } from './organization-logs-page.component';

describe('OrganizationLogsPageComponent', () => {
  let http: HttpTestingController;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [OrganizationLogsPageComponent],
      providers: [
        provideHttpClient(),
        provideHttpClientTesting(),
        { provide: API_BASE_URL, useValue: 'http://localhost:8080' },
      ],
    }).compileComponents();
    http = TestBed.inject(HttpTestingController);
  });

  afterEach(() => http.verify());

  it('loads organization activity on its own page', () => {
    const fixture = TestBed.createComponent(OrganizationLogsPageComponent);
    fixture.detectChanges();

    const request = http.expectOne('http://localhost:8080/api/v1/audit-logs');
    expect(request.request.method).toBe('GET');
    request.flush({
      logs: [
        {
          id: 'log-1',
          action: 'task_updated',
          entity_type: 'TASK',
          entity_id: 'task-1',
          actor_name: 'Taylor Team Member',
          created_at: '2026-03-01T10:00:00Z',
        },
      ],
      page: 1,
      page_size: 20,
      total: 1,
    });
    fixture.detectChanges();

    expect(fixture.nativeElement.textContent).toContain('Organization Logs');
    expect(fixture.nativeElement.textContent).toContain('task updated');
    expect(fixture.nativeElement.textContent).toContain('Taylor Team Member');
    expect(fixture.nativeElement.textContent).toContain('Action');
    expect(fixture.nativeElement.textContent).toContain('Actor');
    expect(fixture.nativeElement.textContent).toContain('Entity');
    expect(fixture.nativeElement.textContent).toContain('Date and time');
    expect(fixture.nativeElement.textContent).not.toContain('Record ID');
    expect(fixture.nativeElement.textContent).not.toContain('task-1');
    expect(
      Array.from(fixture.nativeElement.querySelectorAll('thead th'), (heading: Element) => heading.textContent?.trim()),
    ).toEqual(['Action', 'Actor', 'Entity', 'Date and time']);
    expect(fixture.nativeElement.querySelector('.table-wrap table')).not.toBeNull();
  });

  it('shows a consistent empty state when there are no organization logs', () => {
    const fixture = TestBed.createComponent(OrganizationLogsPageComponent);
    fixture.detectChanges();

    http.expectOne('http://localhost:8080/api/v1/audit-logs').flush({ logs: [], page: 1, page_size: 20, total: 0 });
    fixture.detectChanges();

    expect(fixture.nativeElement.textContent).toContain('No organization activity yet');
    expect(fixture.nativeElement.querySelector('.empty-panel')).not.toBeNull();
    expect(fixture.nativeElement.querySelector('.table-wrap')).toBeNull();
  });
});
