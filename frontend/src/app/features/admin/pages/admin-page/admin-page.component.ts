import { DatePipe } from '@angular/common';
import { ChangeDetectionStrategy, Component, DestroyRef, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { finalize } from 'rxjs';
import { AdminApiService } from '../../data/admin-api.service';
import type { AuditLog, Organization } from '../../models/admin.models';

@Component({
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [DatePipe],
  selector: 'app-admin-page',
  styleUrl: './admin-page.component.scss',
  templateUrl: './admin-page.component.html',
})
export class AdminPageComponent {
  private readonly api = inject(AdminApiService);
  private readonly destroyRef = inject(DestroyRef);

  protected readonly organizations = signal<Organization[]>([]);
  protected readonly auditLogs = signal<AuditLog[]>([]);
  protected readonly loading = signal(true);
  protected readonly error = signal<string | null>(null);
  protected readonly updatingID = signal<string | null>(null);

  constructor() {
    this.load();
  }

  setStatus(organization: Organization): void {
    if (this.updatingID() !== null) {
      return;
    }
    const status = organization.status === 'ACTIVE' ? 'INACTIVE' : 'ACTIVE';
    this.updatingID.set(organization.id);
    this.error.set(null);
    this.api
      .setOrganizationStatus(organization.id, status)
      .pipe(
        takeUntilDestroyed(this.destroyRef),
        finalize(() => this.updatingID.set(null)),
      )
      .subscribe({
        next: (response) => {
          this.organizations.update((items) =>
            items.map((item) => (item.id === organization.id ? response.organization : item)),
          );
        },
        error: () => this.error.set('Organization status could not be updated.'),
      });
  }

  private load(): void {
    this.loading.set(true);
    this.api
      .listOrganizations()
      .pipe(takeUntilDestroyed(this.destroyRef))
      .subscribe({
        next: (response) => {
          this.organizations.set(response.organizations);
          this.api
            .listAuditLogs()
            .pipe(
              takeUntilDestroyed(this.destroyRef),
              finalize(() => this.loading.set(false)),
            )
            .subscribe({
              next: (auditResponse) => this.auditLogs.set(auditResponse.logs),
              error: () => {
                this.error.set('Organizations loaded, but audit logs could not be loaded.');
                this.loading.set(false);
              },
            });
        },
        error: () => {
          this.error.set('Organizations could not be loaded.');
          this.loading.set(false);
        },
      });
  }
}
