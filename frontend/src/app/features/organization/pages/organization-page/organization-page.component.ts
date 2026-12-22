import { DatePipe } from '@angular/common';
import { ChangeDetectionStrategy, Component, DestroyRef, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { finalize } from 'rxjs';
import { getApiErrorMessage } from '../../../../shared/utils/api-error-message';
import { OrganizationApiService } from '../../data/organization-api.service';
import { OrganizationAuditApiService } from '../../data/organization-audit-api.service';
import type { OrganizationAuditLog } from '../../models/organization-audit.models';
import type { UpdateOrganizationProfileRequest } from '../../models/organization-profile.models';

@Component({
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [DatePipe, ReactiveFormsModule],
  selector: 'app-organization-page',
  styleUrl: './organization-page.component.scss',
  templateUrl: './organization-page.component.html',
})
export class OrganizationPageComponent {
  private readonly profileApi = inject(OrganizationApiService);
  private readonly api = inject(OrganizationAuditApiService);
  private readonly destroyRef = inject(DestroyRef);
  private readonly formBuilder = inject(FormBuilder);

  protected readonly logs = signal<OrganizationAuditLog[]>([]);
  protected readonly logsLoading = signal(true);
  protected readonly logsError = signal<string | null>(null);
  protected readonly profileLoading = signal(true);
  protected readonly profileSaving = signal(false);
  protected readonly profileError = signal<string | null>(null);
  protected readonly profileSuccess = signal<string | null>(null);
  protected readonly profileForm = this.formBuilder.nonNullable.group({
    name: ['', [Validators.required, Validators.maxLength(200)]],
    contact_name: ['', Validators.maxLength(200)],
    contact_email: ['', [Validators.email, Validators.maxLength(320)]],
    contact_phone: ['', Validators.maxLength(40)],
  });

  constructor() {
    this.loadProfile();
    this.api
      .list()
      .pipe(takeUntilDestroyed(this.destroyRef))
      .subscribe({
        next: (response) => {
          this.logs.set(response.logs);
          this.logsLoading.set(false);
        },
        error: () => {
          this.logsError.set('Organization audit logs could not be loaded.');
          this.logsLoading.set(false);
        },
      });
  }

  saveProfile(): void {
    if (this.profileForm.invalid || this.profileSaving()) {
      this.profileForm.markAllAsTouched();
      return;
    }
    const form = this.profileForm.getRawValue();
    const request: UpdateOrganizationProfileRequest = {
      name: form.name.trim(),
      contact_name: form.contact_name.trim(),
      contact_email: form.contact_email.trim(),
      contact_phone: form.contact_phone.trim(),
    };
    this.profileSaving.set(true);
    this.profileError.set(null);
    this.profileSuccess.set(null);
    this.profileApi
      .updateProfile(request)
      .pipe(
        takeUntilDestroyed(this.destroyRef),
        finalize(() => this.profileSaving.set(false)),
      )
      .subscribe({
        next: ({ organization }) => {
          this.profileForm.patchValue({
            name: organization.name,
            contact_name: organization.contact_name,
            contact_email: organization.contact_email,
            contact_phone: organization.contact_phone,
          });
          this.profileSuccess.set('Organization profile updated.');
        },
        error: (error: unknown) => this.profileError.set(getApiErrorMessage(error)),
      });
  }

  private loadProfile(): void {
    this.profileLoading.set(true);
    this.profileApi
      .getProfile()
      .pipe(
        takeUntilDestroyed(this.destroyRef),
        finalize(() => this.profileLoading.set(false)),
      )
      .subscribe({
        next: ({ organization }) =>
          this.profileForm.patchValue({
            name: organization.name,
            contact_name: organization.contact_name,
            contact_email: organization.contact_email,
            contact_phone: organization.contact_phone,
          }),
        error: (error: unknown) => this.profileError.set(getApiErrorMessage(error)),
      });
  }
}
