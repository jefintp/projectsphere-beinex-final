import { DatePipe } from '@angular/common';
import { ChangeDetectionStrategy, Component, DestroyRef, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { OrganizationAuditApiService } from '../../data/organization-audit-api.service';
import type { OrganizationAuditLog } from '../../models/organization-audit.models';

@Component({
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [DatePipe],
  selector: 'app-organization-page',
  styleUrl: './organization-page.component.scss',
  templateUrl: './organization-page.component.html',
})
export class OrganizationPageComponent {
  private readonly api = inject(OrganizationAuditApiService);
  private readonly destroyRef = inject(DestroyRef);

  protected readonly logs = signal<OrganizationAuditLog[]>([]);
  protected readonly loading = signal(true);
  protected readonly error = signal<string | null>(null);

  constructor() {
    this.api
      .list()
      .pipe(takeUntilDestroyed(this.destroyRef))
      .subscribe({
        next: (response) => {
          this.logs.set(response.logs);
          this.loading.set(false);
        },
        error: () => {
          this.error.set('Organization audit logs could not be loaded.');
          this.loading.set(false);
        },
      });
  }
}
