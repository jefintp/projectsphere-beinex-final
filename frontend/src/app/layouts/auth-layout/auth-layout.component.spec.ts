import { TestBed } from '@angular/core/testing';
import { provideRouter } from '@angular/router';
import { describe, expect, it } from 'vitest';
import { AuthLayoutComponent } from './auth-layout.component';

describe('AuthLayoutComponent', () => {
  it('links the ProjectSphere brand to the home page', async () => {
    await TestBed.configureTestingModule({
      imports: [AuthLayoutComponent],
      providers: [provideRouter([])],
    }).compileComponents();

    const fixture = TestBed.createComponent(AuthLayoutComponent);
    fixture.detectChanges();

    const brandLink = fixture.nativeElement.querySelector('.auth-story-brand') as HTMLAnchorElement;
    expect(brandLink.getAttribute('href')).toBe('/');
    expect(brandLink.getAttribute('aria-label')).toBe('ProjectSphere home');
  });
});
