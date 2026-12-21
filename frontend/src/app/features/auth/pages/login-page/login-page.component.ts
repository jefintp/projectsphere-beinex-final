import { ChangeDetectionStrategy, Component, DestroyRef, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { ReactiveFormsModule, FormBuilder, Validators } from '@angular/forms';
import { ActivatedRoute, Router, RouterLink } from '@angular/router';
import { finalize } from 'rxjs';
import { AuthService } from '../../../../core/auth/auth.service';
import { ButtonComponent } from '../../../../shared/components/atoms/button/button.component';
import { FormFieldComponent } from '../../../../shared/components/molecules/form-field/form-field.component';
import { getApiErrorMessage } from '../../../../shared/utils/api-error-message';

@Component({
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [ButtonComponent, FormFieldComponent, ReactiveFormsModule, RouterLink],
  selector: 'app-login-page',
  styleUrl: './login-page.component.scss',
  templateUrl: './login-page.component.html',
})
export class LoginPageComponent {
  private readonly auth = inject(AuthService);
  private readonly route = inject(ActivatedRoute);
  private readonly destroyRef = inject(DestroyRef);
  private readonly formBuilder = inject(FormBuilder);
  private readonly router = inject(Router);

  protected readonly submitting = signal(false);
  protected readonly errorMessage = signal<string | null>(null);
  protected readonly loginForm = this.formBuilder.nonNullable.group({
    email: ['', [Validators.required, Validators.email]],
    password: ['', [Validators.required, Validators.maxLength(72)]],
  });

  constructor() {
    if (this.route.snapshot.queryParamMap.get('session') === 'expired') {
      this.errorMessage.set('Your session expired. Sign in again.');
    } else if (this.route.snapshot.queryParamMap.get('logout') === 'failed') {
      this.errorMessage.set('You are signed out locally, but the server could not confirm logout.');
    }
  }

  submit(): void {
    if (this.loginForm.invalid) {
      this.loginForm.markAllAsTouched();
      return;
    }

    this.submitting.set(true);
    this.errorMessage.set(null);
    this.auth
      .login(this.loginForm.getRawValue())
      .pipe(
        takeUntilDestroyed(this.destroyRef),
        finalize(() => this.submitting.set(false)),
      )
      .subscribe({
        next: () => void this.router.navigateByUrl('/dashboard'),
        error: (error: unknown) => this.showError(error),
      });
  }

  private showError(error: unknown): void {
    this.errorMessage.set(getApiErrorMessage(error, { unauthorizedMessage: 'Email or password is incorrect.' }));
  }
}
