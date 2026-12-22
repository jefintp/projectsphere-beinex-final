import { DatePipe } from '@angular/common';
import { ChangeDetectionStrategy, Component, DestroyRef, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { finalize, forkJoin } from 'rxjs';
import { getApiErrorMessage } from '../../../../shared/utils/api-error-message';
import { AdminApiService } from '../../data/admin-api.service';
import type { AuditLog } from '../../models/admin.models';

@Component({
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [DatePipe],
  selector: 'app-platform-audit-page',
  styleUrl: './platform-audit-page.component.scss',
  templateUrl: './platform-audit-page.component.html',
})
export class PlatformAuditPageComponent {
  private readonly api = inject(AdminApiService);
  private readonly destroyRef = inject(DestroyRef);

  protected readonly auditLogs = signal<AuditLog[]>([]);
  protected readonly organizationNames = signal<Record<string, string>>({});
  protected readonly loading = signal(true);
  protected readonly error = signal<string | null>(null);

  constructor() {
    this.load();
  }

  load(): void {
    this.loading.set(true);
    this.error.set(null);
    forkJoin({
      organizations: this.api.listOrganizations(),
      auditLogs: this.api.listAuditLogs(),
    })
      .pipe(
        takeUntilDestroyed(this.destroyRef),
        finalize(() => this.loading.set(false)),
      )
      .subscribe({
        next: ({ organizations, auditLogs }) => {
          const namesById: Record<string, string> = {};
          for (const organization of organizations.organizations) {
            namesById[organization.id] = organization.name;
          }
          this.organizationNames.set(namesById);
          this.auditLogs.set(auditLogs.logs);
        },
        error: (error: unknown) => this.error.set(getApiErrorMessage(error)),
      });
  }
}
