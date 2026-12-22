import { provideHttpClient } from '@angular/common/http';
import { HttpTestingController, provideHttpClientTesting } from '@angular/common/http/testing';
import { Component } from '@angular/core';
import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { afterEach, beforeEach, describe, expect, it } from 'vitest';
import { API_BASE_URL } from '../../../../core/api/api-base-url';
import { ProjectFormPageComponent } from './project-form-page.component';

@Component({ selector: 'app-project-route-stub', standalone: true, template: '' })
class ProjectRouteStubComponent {}

describe('ProjectFormPageComponent', () => {
  let http: HttpTestingController;

  beforeEach(async () => {
    await TestBed.configureTestingModule({
      imports: [ProjectFormPageComponent],
      providers: [
        provideHttpClient(),
        provideHttpClientTesting(),
        provideRouter([{ path: 'projects/:projectId', component: ProjectRouteStubComponent }]),
        { provide: API_BASE_URL, useValue: 'http://localhost:8080' },
      ],
    }).compileComponents();
    http = TestBed.inject(HttpTestingController);
  });

  afterEach(() => http.verify());

  it('constrains both date calendars and blocks an end date before the start date', async () => {
    const fixture = TestBed.createComponent(ProjectFormPageComponent);
    fixture.detectChanges();

    const name = fixture.nativeElement.querySelector('input[formControlName="name"]') as HTMLInputElement;
    const startDate = fixture.nativeElement.querySelector('input[formControlName="start_date"]') as HTMLInputElement;
    const endDate = fixture.nativeElement.querySelector('input[formControlName="end_date"]') as HTMLInputElement;
    name.value = 'Calendar validation';
    name.dispatchEvent(new Event('input'));
    startDate.value = '2026-03-10';
    startDate.dispatchEvent(new Event('input'));
    endDate.value = '2026-03-09';
    endDate.dispatchEvent(new Event('input'));
    fixture.detectChanges();

    expect(startDate.getAttribute('max')).toBe('2026-03-09');
    expect(endDate.getAttribute('min')).toBe('2026-03-10');
    (fixture.nativeElement.querySelector('button[type="submit"]') as HTMLButtonElement).click();
    fixture.detectChanges();
    expect(fixture.nativeElement.textContent).toContain('End date cannot be before the start date.');
    http.expectNone('http://localhost:8080/api/v1/projects');

    endDate.value = '2026-03-10';
    endDate.dispatchEvent(new Event('input'));
    fixture.detectChanges();
    expect(fixture.nativeElement.textContent).not.toContain('End date cannot be before the start date.');

    (fixture.nativeElement.querySelector('button[type="submit"]') as HTMLButtonElement).click();
    const request = http.expectOne('http://localhost:8080/api/v1/projects');
    expect(request.request.body).toMatchObject({ start_date: '2026-03-10', end_date: '2026-03-10' });
    request.flush({ project: { id: 'project-1' } });
    await fixture.whenStable();
  });
});
