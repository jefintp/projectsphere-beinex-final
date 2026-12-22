import { DatePipe } from '@angular/common';
import { ChangeDetectionStrategy, Component, DestroyRef, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { finalize } from 'rxjs';
import { getApiErrorMessage } from '../../../../shared/utils/api-error-message';
import { AdminApiService } from '../../data/admin-api.service';
import type { CreateOrganizationRequest, Organization } from '../../models/admin.models';

@Component({
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [DatePipe, ReactiveFormsModule],
  selector: 'app-admin-page',
  styleUrl: './admin-page.component.scss',
  templateUrl: './admin-page.component.html',
})
export class AdminPageComponent {
  private readonly api = inject(AdminApiService);
  private readonly destroyRef = inject(DestroyRef);
  private readonly formBuilder = inject(FormBuilder);

  protected readonly organizations = signal<Organization[]>([]);
  protected readonly selectedOrganization = signal<Organization | null>(null);
  protected readonly selectedOrganizationId = signal<string | null>(null);
  protected readonly organizationDetailsLoading = signal(false);
  protected readonly organizationDetailsError = signal<string | null>(null);
  protected readonly loading = signal(true);
  protected readonly creating = signal(false);
  protected readonly createFormOpen = signal(false);
  protected readonly successMessage = signal<string | null>(null);
  protected readonly error = signal<string | null>(null);
  protected readonly updatingID = signal<string | null>(null);
  protected readonly createForm = this.formBuilder.nonNullable.group({
    name: ['', [Validators.required, Validators.maxLength(200)]],
    contact_name: ['', Validators.maxLength(200)],
    contact_email: ['', [Validators.email, Validators.maxLength(320)]],
    contact_phone: ['', Validators.maxLength(40)],
    admin_name: ['', [Validators.required, Validators.maxLength(200)]],
    admin_email: ['', [Validators.required, Validators.email, Validators.maxLength(320)]],
    admin_password: ['', [Validators.required, Validators.minLength(12), Validators.maxLength(72)]],
  });
  private organizationDetailsRequestId = 0;

  constructor() {
    this.load();
  }

  openCreateForm(): void {
    this.createForm.reset({
      name: '',
      contact_name: '',
      contact_email: '',
      contact_phone: '',
      admin_name: '',
      admin_email: '',
      admin_password: '',
    });
    this.createFormOpen.set(true);
    this.successMessage.set(null);
    this.error.set(null);
  }

  cancelCreate(): void {
    this.createFormOpen.set(false);
    this.error.set(null);
  }

  createOrganization(): void {
    if (this.createForm.invalid || this.creating()) {
      this.createForm.markAllAsTouched();
      return;
    }
    const form = this.createForm.getRawValue();
    const request: CreateOrganizationRequest = {
      name: form.name.trim(),
      contact_name: form.contact_name.trim(),
      contact_email: form.contact_email.trim(),
      contact_phone: form.contact_phone.trim(),
      admin_name: form.admin_name.trim(),
      admin_email: form.admin_email.trim(),
      admin_password: form.admin_password,
    };
    this.creating.set(true);
    this.successMessage.set(null);
    this.error.set(null);
    this.api
      .createOrganization(request)
      .pipe(
        takeUntilDestroyed(this.destroyRef),
        finalize(() => this.creating.set(false)),
      )
      .subscribe({
        next: ({ organization }) => {
          this.createFormOpen.set(false);
          this.successMessage.set(
            `${organization.name} was created. Initial Organization Admin: ${request.admin_email}.`,
          );
          this.createForm.reset({
            name: '',
            contact_name: '',
            contact_email: '',
            contact_phone: '',
            admin_name: '',
            admin_email: '',
            admin_password: '',
          });
          this.load();
        },
        error: (error: unknown) => this.error.set(getApiErrorMessage(error)),
      });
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
          this.selectedOrganization.update((selected) =>
            selected?.id === organization.id ? response.organization : selected,
          );
        },
        error: () => this.error.set('Organization status could not be updated.'),
      });
  }

  viewOrganization(organization: Organization): void {
    if (this.selectedOrganizationId() === organization.id) {
      this.closeOrganizationDetails();
      return;
    }

    this.selectedOrganizationId.set(organization.id);
    this.selectedOrganization.set(organization);
    this.loadOrganizationDetails(organization.id);
  }

  closeOrganizationDetails(): void {
    this.organizationDetailsRequestId += 1;
    this.selectedOrganizationId.set(null);
    this.selectedOrganization.set(null);
    this.organizationDetailsError.set(null);
    this.organizationDetailsLoading.set(false);
  }

  retryOrganizationDetails(): void {
    const organizationId = this.selectedOrganizationId();
    if (organizationId) {
      this.loadOrganizationDetails(organizationId);
    }
  }

  private load(): void {
    this.loading.set(true);
    this.error.set(null);
    this.api
      .listOrganizations()
      .pipe(
        takeUntilDestroyed(this.destroyRef),
        finalize(() => this.loading.set(false)),
      )
      .subscribe({
        next: (response) => this.organizations.set(response.organizations),
        error: (error: unknown) => this.error.set(getApiErrorMessage(error)),
      });
  }

  private loadOrganizationDetails(organizationId: string): void {
    const requestId = ++this.organizationDetailsRequestId;
    this.organizationDetailsError.set(null);
    this.organizationDetailsLoading.set(true);
    this.api
      .getOrganization(organizationId)
      .pipe(
        takeUntilDestroyed(this.destroyRef),
        finalize(() => {
          if (requestId === this.organizationDetailsRequestId) {
            this.organizationDetailsLoading.set(false);
          }
        }),
      )
      .subscribe({
        next: ({ organization }) => {
          if (requestId === this.organizationDetailsRequestId) {
            this.selectedOrganization.set(organization);
          }
        },
        error: (error: unknown) => {
          if (requestId === this.organizationDetailsRequestId) {
            this.organizationDetailsError.set(getApiErrorMessage(error));
          }
        },
      });
  }
}
