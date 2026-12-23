import { ChangeDetectionStrategy, Component, DestroyRef, computed, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import {
  AbstractControl,
  FormBuilder,
  ReactiveFormsModule,
  ValidationErrors,
  ValidatorFn,
  Validators,
} from '@angular/forms';
import { ActivatedRoute, Router, RouterLink } from '@angular/router';
import { finalize } from 'rxjs';
import { AuthService } from '../../../../core/auth/auth.service';
import { getApiErrorMessage } from '../../../../shared/utils/api-error-message';
import { OrganizationApiService } from '../../../organization/data/organization-api.service';
import type { OrganizationUser } from '../../../organization/models/organization-profile.models';
import { ProjectsApiService } from '../../data/projects-api.service';
import type { ProjectPriority, ProjectRequest, ProjectStatus } from '../../models/project.models';

const dateRangeValidator: ValidatorFn = (control: AbstractControl): ValidationErrors | null => {
  const startDateValue: unknown = control.get('start_date')?.value;
  const endDateValue: unknown = control.get('end_date')?.value;
  const startDate = typeof startDateValue === 'string' ? startDateValue : '';
  const endDate = typeof endDateValue === 'string' ? endDateValue : '';
  return startDate && endDate && endDate < startDate ? { invalidDateRange: true } : null;
};

@Component({
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [ReactiveFormsModule, RouterLink],
  selector: 'app-project-form-page',
  styleUrl: './project-form-page.component.scss',
  templateUrl: './project-form-page.component.html',
})
export class ProjectFormPageComponent {
  private readonly api = inject(ProjectsApiService);
  private readonly auth = inject(AuthService);
  private readonly destroyRef = inject(DestroyRef);
  private readonly formBuilder = inject(FormBuilder);
  private readonly organizationApi = inject(OrganizationApiService);
  private readonly route = inject(ActivatedRoute);
  private readonly router = inject(Router);

  protected readonly projectId = this.route.snapshot.paramMap.get('projectId');
  protected readonly editing = signal(this.projectId !== null);
  protected readonly projectLoaded = signal(false);
  protected readonly loading = signal(false);
  protected readonly projectManagers = signal<OrganizationUser[]>([]);
  protected readonly projectManagersLoading = signal(false);
  protected readonly projectManagersError = signal<string | null>(null);
  protected readonly isOrganizationAdmin = computed(() => this.auth.currentUser()?.role === 'ORGANIZATION_ADMIN');
  protected readonly submitting = signal(false);
  protected readonly errorMessage = signal<string | null>(null);
  protected readonly projectForm = this.formBuilder.nonNullable.group(
    {
      name: ['', [Validators.required, Validators.maxLength(200)]],
      description: ['', [Validators.maxLength(10000)]],
      project_manager_id: [''],
      status: ['PLANNED' as ProjectStatus, [Validators.required]],
      priority: ['MEDIUM' as ProjectPriority, [Validators.required]],
      start_date: [''],
      end_date: [''],
    },
    { validators: dateRangeValidator },
  );

  constructor() {
    if (this.projectId) {
      this.loadProject(this.projectId);
    } else if (this.isOrganizationAdmin()) {
      this.projectForm.controls.project_manager_id.addValidators(Validators.required);
      this.loadProjectManagers();
    }
  }

  submit(): void {
    if (this.projectForm.invalid) {
      this.projectForm.markAllAsTouched();
      return;
    }
    const form = this.projectForm.getRawValue();
    const request: ProjectRequest = {
      name: form.name.trim(),
      description: form.description.trim(),
      status: form.status,
      priority: form.priority,
      start_date: form.start_date || undefined,
      end_date: form.end_date || undefined,
    };
    if (!this.editing() && this.isOrganizationAdmin()) {
      request.project_manager_id = form.project_manager_id;
    }
    this.submitting.set(true);
    this.errorMessage.set(null);
    const request$ =
      this.projectId === null ? this.api.createProject(request) : this.api.updateProject(this.projectId, request);
    request$
      .pipe(
        takeUntilDestroyed(this.destroyRef),
        finalize(() => this.submitting.set(false)),
      )
      .subscribe({
        next: ({ project }) => void this.router.navigate(['/projects', project.id]),
        error: (error: unknown) => this.errorMessage.set(getApiErrorMessage(error)),
      });
  }

  retryLoad(): void {
    if (this.projectId) {
      this.loadProject(this.projectId);
    }
  }

  retryLoadProjectManagers(): void {
    this.loadProjectManagers();
  }

  private loadProjectManagers(): void {
    this.projectManagersLoading.set(true);
    this.projectManagersError.set(null);
    this.organizationApi
      .listProjectManagers()
      .pipe(
        takeUntilDestroyed(this.destroyRef),
        finalize(() => this.projectManagersLoading.set(false)),
      )
      .subscribe({
        next: (managers) => this.projectManagers.set(managers),
        error: (error: unknown) => this.projectManagersError.set(getApiErrorMessage(error)),
      });
  }

  private loadProject(projectId: string): void {
    this.loading.set(true);
    this.errorMessage.set(null);
    this.api
      .getProject(projectId)
      .pipe(
        takeUntilDestroyed(this.destroyRef),
        finalize(() => this.loading.set(false)),
      )
      .subscribe({
        next: ({ project }) => {
          this.projectForm.patchValue({
            name: project.name,
            description: project.description,
            status: project.status,
            priority: project.priority,
            start_date: project.start_date ?? '',
            end_date: project.end_date ?? '',
          });
          this.projectLoaded.set(true);
        },
        error: (error: unknown) => this.errorMessage.set(getApiErrorMessage(error)),
      });
  }
}
