import { ChangeDetectionStrategy, Component, DestroyRef, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import {
  AbstractControl,
  FormBuilder,
  ReactiveFormsModule,
  ValidationErrors,
  ValidatorFn,
  Validators,
} from '@angular/forms';
import { finalize } from 'rxjs';
import { AuthService } from '../../../../core/auth/auth.service';
import { getApiErrorMessage } from '../../../../shared/utils/api-error-message';

const passwordValidator: ValidatorFn = (control: AbstractControl): ValidationErrors | null => {
  const currentPassword: unknown = control.get('current_password')?.value;
  const newPassword: unknown = control.get('new_password')?.value;
  const confirmation: unknown = control.get('confirm_password')?.value;
  if (typeof currentPassword !== 'string' || typeof newPassword !== 'string' || typeof confirmation !== 'string') {
    return null;
  }
  if (newPassword !== confirmation) {
    return { passwordMismatch: true };
  }
  return currentPassword === newPassword ? { passwordUnchanged: true } : null;
};

@Component({
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [ReactiveFormsModule],
  selector: 'app-change-password-page',
  styleUrl: './change-password-page.component.scss',
  templateUrl: './change-password-page.component.html',
})
export class ChangePasswordPageComponent {
  private readonly auth = inject(AuthService);
  private readonly destroyRef = inject(DestroyRef);
  private readonly formBuilder = inject(FormBuilder);

  protected readonly submitting = signal(false);
  protected readonly errorMessage = signal<string | null>(null);
  protected readonly successMessage = signal<string | null>(null);
  protected readonly form = this.formBuilder.nonNullable.group(
    {
      current_password: ['', [Validators.required, Validators.maxLength(72)]],
      new_password: ['', [Validators.required, Validators.minLength(12), Validators.maxLength(72)]],
      confirm_password: ['', Validators.required],
    },
    { validators: passwordValidator },
  );

  protected get confirmationError(): string | null {
    if (!this.form.controls.confirm_password.touched) {
      return null;
    }
    if (this.form.hasError('passwordMismatch')) {
      return 'The new passwords do not match.';
    }
    if (this.form.hasError('passwordUnchanged')) {
      return 'Choose a password different from your current password.';
    }
    return null;
  }

  submit(): void {
    if (this.form.invalid || this.submitting()) {
      this.form.markAllAsTouched();
      return;
    }
    const { current_password, new_password } = this.form.getRawValue();
    this.submitting.set(true);
    this.errorMessage.set(null);
    this.successMessage.set(null);
    this.auth
      .changePassword({ current_password, new_password })
      .pipe(
        takeUntilDestroyed(this.destroyRef),
        finalize(() => this.submitting.set(false)),
      )
      .subscribe({
        next: () => {
          this.form.reset();
          this.successMessage.set('Your password has been changed. Other active sessions have been signed out.');
        },
        error: (error: unknown) => this.errorMessage.set(getApiErrorMessage(error)),
      });
  }
}
