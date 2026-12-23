import { DatePipe } from '@angular/common';
import { ChangeDetectionStrategy, Component, DestroyRef, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { finalize } from 'rxjs';
import { getApiErrorMessage } from '../../../../shared/utils/api-error-message';
import { OrganizationAuditApiService } from '../../data/organization-audit-api.service';
import type { OrganizationAuditLog } from '../../models/organization-audit.models';

@Component({
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [DatePipe],
  selector: 'app-organization-logs-page',
  styleUrl: './organization-logs-page.component.scss',
  templateUrl: './organization-logs-page.component.html',
})
export class OrganizationLogsPageComponent {
  private readonly api = inject(OrganizationAuditApiService);
  private readonly destroyRef = inject(DestroyRef);

  protected readonly logs = signal<OrganizationAuditLog[]>([]);
  protected readonly loading = signal(true);
  protected readonly error = signal<string | null>(null);

  constructor() {
    this.load();
  }

  load(): void {
    this.loading.set(true);
    this.error.set(null);
    this.api
      .list()
      .pipe(
        takeUntilDestroyed(this.destroyRef),
        finalize(() => this.loading.set(false)),
      )
      .subscribe({
        next: (response) => this.logs.set(response.logs),
        error: (error: unknown) => this.error.set(getApiErrorMessage(error)),
      });
  }
}
