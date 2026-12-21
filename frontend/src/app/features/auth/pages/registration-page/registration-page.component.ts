import { ChangeDetectionStrategy, Component, DestroyRef, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import type { AbstractControl, ValidationErrors, ValidatorFn } from '@angular/forms';
import { RouterLink } from '@angular/router';
import { finalize } from 'rxjs';
import { AuthService } from '../../../../core/auth/auth.service';
import { ButtonComponent } from '../../../../shared/components/atoms/button/button.component';
import { FormFieldComponent } from '../../../../shared/components/molecules/form-field/form-field.component';
import { getApiErrorMessage } from '../../../../shared/utils/api-error-message';

const passwordMatchValidator: ValidatorFn = (control: AbstractControl): ValidationErrors | null => {
  const password: unknown = control.get('password')?.value;
  const confirmation: unknown = control.get('passwordConfirmation')?.value;

  if (typeof password !== 'string' || typeof confirmation !== 'string' || confirmation.length === 0) {
    return null;
  }

  return password === confirmation ? null : { passwordMismatch: true };
};

@Component({
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [ButtonComponent, FormFieldComponent, ReactiveFormsModule, RouterLink],
  selector: 'app-registration-page',
  styleUrl: './registration-page.component.scss',
  templateUrl: './registration-page.component.html',
})
export class RegistrationPageComponent {
  private readonly auth = inject(AuthService);
  private readonly destroyRef = inject(DestroyRef);
  private readonly formBuilder = inject(FormBuilder);

  protected readonly submitting = signal(false);
  protected readonly registrationSucceeded = signal(false);
  protected readonly errorMessage = signal<string | null>(null);
  protected readonly registrationForm = this.formBuilder.nonNullable.group(
    {
      organizationName: ['', [Validators.required, Validators.maxLength(200)]],
      adminName: ['', [Validators.required, Validators.maxLength(200)]],
      email: ['', [Validators.required, Validators.email]],
      password: ['', [Validators.required, Validators.minLength(12), Validators.maxLength(72)]],
      passwordConfirmation: ['', Validators.required],
    },
    { validators: passwordMatchValidator },
  );
  protected get passwordConfirmationError(): string | null {
    const confirmation = this.registrationForm.controls.passwordConfirmation;
    return confirmation.touched && this.registrationForm.hasError('passwordMismatch')
      ? 'Passwords do not match.'
      : null;
  }

  submit(): void {
    if (this.registrationForm.invalid || this.submitting()) {
      this.registrationForm.markAllAsTouched();
      return;
    }

    const { organizationName, adminName, email, password } = this.registrationForm.getRawValue();
    this.submitting.set(true);
    this.errorMessage.set(null);
    this.auth
      .register({
        organization_name: organizationName.trim(),
        admin_name: adminName.trim(),
        email: email.trim(),
        password,
      })
      .pipe(
        takeUntilDestroyed(this.destroyRef),
        finalize(() => this.submitting.set(false)),
      )
      .subscribe({
        next: () => {
          this.registrationForm.reset();
          this.registrationSucceeded.set(true);
        },
        error: (error: unknown) => this.errorMessage.set(getApiErrorMessage(error)),
      });
  }
}
