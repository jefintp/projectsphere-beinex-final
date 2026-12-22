import { ChangeDetectionStrategy, Component, computed, DestroyRef, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { finalize } from 'rxjs';
import { AuthService } from '../../../../core/auth/auth.service';
import { getApiErrorMessage } from '../../../../shared/utils/api-error-message';
import { UsersApiService } from '../../data/users-api.service';
import type {
  CreateOrganizationUserRequest,
  OrganizationUser,
  TenantRole,
  UpdateOrganizationUserRequest,
} from '../../models/user.models';

const pageSize = 20;
const roles: readonly TenantRole[] = ['ORGANIZATION_ADMIN', 'PROJECT_MANAGER', 'TEAM_MEMBER'];

function isTenantRole(value: string): value is TenantRole {
  return value === 'ORGANIZATION_ADMIN' || value === 'PROJECT_MANAGER' || value === 'TEAM_MEMBER';
}

@Component({
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [ReactiveFormsModule],
  selector: 'app-users-page',
  styleUrl: './users-page.component.scss',
  templateUrl: './users-page.component.html',
})
export class UsersPageComponent {
  private readonly api = inject(UsersApiService);
  private readonly auth = inject(AuthService);
  private readonly destroyRef = inject(DestroyRef);
  private readonly formBuilder = inject(FormBuilder);

  protected readonly users = signal<OrganizationUser[]>([]);
  protected readonly loading = signal(true);
  protected readonly submitting = signal(false);
  protected readonly savingUserId = signal<string | null>(null);
  protected readonly page = signal(1);
  protected readonly total = signal(0);
  protected readonly pageCount = computed(() => Math.max(1, Math.ceil(this.total() / pageSize)));
  protected readonly createFormOpen = signal(false);
  protected readonly editingUserId = signal<string | null>(null);
  protected readonly errorMessage = signal<string | null>(null);
  protected readonly successMessage = signal<string | null>(null);
  protected readonly roleOptions = roles;
  protected readonly currentUserId = computed(() => this.auth.currentUser()?.id ?? null);
  protected readonly selectedRoles = signal<Record<string, TenantRole>>({});

  protected readonly createForm = this.formBuilder.nonNullable.group({
    name: ['', [Validators.required, Validators.maxLength(200)]],
    email: ['', [Validators.required, Validators.email, Validators.maxLength(320)]],
    password: ['', [Validators.required, Validators.minLength(12), Validators.maxLength(72)]],
    role_code: ['TEAM_MEMBER' as TenantRole, Validators.required],
  });
  protected readonly editForm = this.formBuilder.nonNullable.group({
    name: ['', [Validators.required, Validators.maxLength(200)]],
    email: ['', [Validators.required, Validators.email, Validators.maxLength(320)]],
  });

  constructor() {
    this.loadUsers();
  }

  openCreateForm(): void {
    this.createForm.reset({ name: '', email: '', password: '', role_code: 'TEAM_MEMBER' });
    this.createFormOpen.set(true);
    this.editingUserId.set(null);
    this.clearMessages();
  }

  cancelForm(): void {
    this.createFormOpen.set(false);
    this.editingUserId.set(null);
    this.clearMessages();
  }

  submitCreate(): void {
    if (this.createForm.invalid || this.submitting()) {
      this.createForm.markAllAsTouched();
      return;
    }

    const form = this.createForm.getRawValue();
    const request: CreateOrganizationUserRequest = {
      name: form.name.trim(),
      email: form.email.trim(),
      password: form.password,
      role_code: form.role_code,
    };
    this.submitting.set(true);
    this.clearMessages();
    this.api
      .create(request)
      .pipe(
        takeUntilDestroyed(this.destroyRef),
        finalize(() => this.submitting.set(false)),
      )
      .subscribe({
        next: ({ user }) => {
          this.createFormOpen.set(false);
          this.successMessage.set(`${user.name} was added to the organization.`);
          this.page.set(1);
          this.loadUsers();
        },
        error: (error: unknown) => this.errorMessage.set(getApiErrorMessage(error)),
      });
  }

  beginEdit(user: OrganizationUser): void {
    this.createFormOpen.set(false);
    this.editingUserId.set(user.id);
    this.editForm.reset({ name: user.name, email: user.email });
    this.clearMessages();
  }

  saveEdit(user: OrganizationUser): void {
    if (this.editForm.invalid || this.savingUserId() !== null) {
      this.editForm.markAllAsTouched();
      return;
    }

    const form = this.editForm.getRawValue();
    const request: UpdateOrganizationUserRequest = { name: form.name.trim(), email: form.email.trim() };
    this.savingUserId.set(user.id);
    this.clearMessages();
    this.api
      .update(user.id, request)
      .pipe(
        takeUntilDestroyed(this.destroyRef),
        finalize(() => this.savingUserId.set(null)),
      )
      .subscribe({
        next: ({ user: updatedUser }) => {
          this.replaceUser(updatedUser);
          this.editingUserId.set(null);
          this.successMessage.set(`${updatedUser.name}'s profile was updated.`);
        },
        error: (error: unknown) => this.errorMessage.set(getApiErrorMessage(error)),
      });
  }

  changeRole(user: OrganizationUser, event: Event): void {
    const target = event.target;
    if (!(target instanceof HTMLSelectElement) || this.savingUserId() !== null) {
      return;
    }
    const roleCode = target.value;
    if (!isTenantRole(roleCode) || roleCode === user.role_code) {
      return;
    }

    this.savingUserId.set(user.id);
    this.clearMessages();
    this.api
      .changeRole(user.id, roleCode)
      .pipe(
        takeUntilDestroyed(this.destroyRef),
        finalize(() => this.savingUserId.set(null)),
      )
      .subscribe({
        next: ({ user: updatedUser }) => {
          this.replaceUser(updatedUser);
          this.successMessage.set(`${updatedUser.name}'s role was updated.`);
        },
        error: (error: unknown) => {
          this.errorMessage.set(getApiErrorMessage(error));
          this.selectedRoles.update((selected) => ({ ...selected, [user.id]: user.role_code }));
        },
      });
  }

  setActive(user: OrganizationUser): void {
    if (this.savingUserId() !== null || user.id === this.currentUserId()) {
      return;
    }
    const active = user.membership_status !== 'ACTIVE';
    this.savingUserId.set(user.id);
    this.clearMessages();
    this.api
      .setActive(user.id, active)
      .pipe(
        takeUntilDestroyed(this.destroyRef),
        finalize(() => this.savingUserId.set(null)),
      )
      .subscribe({
        next: ({ user: updatedUser }) => {
          this.replaceUser(updatedUser);
          this.successMessage.set(
            `${updatedUser.name} was ${active ? 'activated' : 'deactivated'} in the organization.`,
          );
        },
        error: (error: unknown) => this.errorMessage.set(getApiErrorMessage(error)),
      });
  }

  roleSelection(user: OrganizationUser): TenantRole {
    return this.selectedRoles()[user.id] ?? user.role_code;
  }

  updateRoleSelection(userId: string, event: Event): void {
    const target = event.target;
    if (!(target instanceof HTMLSelectElement)) {
      return;
    }
    const roleCode = target.value;
    if (!isTenantRole(roleCode)) {
      return;
    }
    this.selectedRoles.update((selected) => ({ ...selected, [userId]: roleCode }));
  }

  changePage(nextPage: number): void {
    if (nextPage < 1 || nextPage > this.pageCount() || this.loading()) {
      return;
    }
    this.page.set(nextPage);
    this.loadUsers();
  }

  loadUsers(): void {
    this.loading.set(true);
    this.errorMessage.set(null);
    this.api
      .list(this.page(), pageSize)
      .pipe(
        takeUntilDestroyed(this.destroyRef),
        finalize(() => this.loading.set(false)),
      )
      .subscribe({
        next: (response) => {
          this.users.set(response.users);
          this.total.set(response.total);
          this.selectedRoles.set({});
        },
        error: (error: unknown) => this.errorMessage.set(getApiErrorMessage(error)),
      });
  }

  private replaceUser(user: OrganizationUser): void {
    this.users.update((users) => users.map((item) => (item.id === user.id ? user : item)));
  }

  private clearMessages(): void {
    this.errorMessage.set(null);
    this.successMessage.set(null);
  }
}
