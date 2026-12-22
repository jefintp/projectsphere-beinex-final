import { DatePipe } from '@angular/common';
import { ChangeDetectionStrategy, Component, DestroyRef, computed, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { FormBuilder, ReactiveFormsModule } from '@angular/forms';
import { RouterLink } from '@angular/router';
import { finalize } from 'rxjs';
import { AuthService } from '../../../../core/auth/auth.service';
import { getApiErrorMessage } from '../../../../shared/utils/api-error-message';
import { ProjectsApiService } from '../../data/projects-api.service';
import type { Project, ProjectListQuery, ProjectPriority, ProjectStatus } from '../../models/project.models';

@Component({
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [DatePipe, ReactiveFormsModule, RouterLink],
  selector: 'app-projects-page',
  styleUrl: './projects-page.component.scss',
  templateUrl: './projects-page.component.html',
})
export class ProjectsPageComponent {
  private readonly api = inject(ProjectsApiService);
  private readonly auth = inject(AuthService);
  private readonly destroyRef = inject(DestroyRef);
  private readonly formBuilder = inject(FormBuilder);

  protected readonly projects = signal<Project[]>([]);
  protected readonly loading = signal(false);
  protected readonly archivingProjectId = signal<string | null>(null);
  protected readonly errorMessage = signal<string | null>(null);
  protected readonly successMessage = signal<string | null>(null);
  protected readonly total = signal(0);
  protected readonly page = signal(1);
  protected readonly pageSize = 10;
  protected readonly canManage = computed(() => {
    const role = this.auth.currentUser()?.role;
    return role === 'ORGANIZATION_ADMIN' || role === 'PROJECT_MANAGER';
  });
  protected readonly pageCount = computed(() => Math.max(1, Math.ceil(this.total() / this.pageSize)));
  protected readonly filters = this.formBuilder.nonNullable.group({
    q: [''],
    status: [''],
    priority: [''],
    sort_by: ['updated_at'],
    sort_order: ['desc'],
  });

  constructor() {
    this.loadProjects();
  }

  search(): void {
    this.loadProjects(1);
  }

  loadProjects(page = this.page(), preserveSuccess = false): void {
    const values = this.filters.getRawValue();
    const query: ProjectListQuery = {
      q: values.q.trim() || undefined,
      status: (values.status || undefined) as ProjectStatus | undefined,
      priority: (values.priority || undefined) as ProjectPriority | undefined,
      sort_by: values.sort_by as ProjectListQuery['sort_by'],
      sort_order: values.sort_order as ProjectListQuery['sort_order'],
      page,
      page_size: this.pageSize,
    };
    this.loading.set(true);
    this.errorMessage.set(null);
    if (!preserveSuccess) {
      this.successMessage.set(null);
    }
    this.api
      .listProjects(query)
      .pipe(
        takeUntilDestroyed(this.destroyRef),
        finalize(() => this.loading.set(false)),
      )
      .subscribe({
        next: (response) => {
          this.projects.set(response.projects);
          this.total.set(response.total);
          this.page.set(response.page);
        },
        error: (error: unknown) => this.errorMessage.set(getApiErrorMessage(error)),
      });
  }

  changePage(page: number): void {
    if (page >= 1 && page <= this.pageCount() && page !== this.page()) {
      this.loadProjects(page);
    }
  }

  archive(project: Project): void {
    if (
      this.archivingProjectId() !== null ||
      !window.confirm(`Archive "${project.name}"? It will no longer be available for active work.`)
    ) {
      return;
    }
    this.archivingProjectId.set(project.id);
    this.errorMessage.set(null);
    this.api
      .archiveProject(project.id)
      .pipe(
        takeUntilDestroyed(this.destroyRef),
        finalize(() => this.archivingProjectId.set(null)),
      )
      .subscribe({
        next: () => {
          this.successMessage.set(`"${project.name}" was archived.`);
          this.loadProjects(this.page(), true);
        },
        error: (error: unknown) => this.errorMessage.set(getApiErrorMessage(error)),
      });
  }

  managerNames(project: Project): string {
    return project.project_managers?.map((manager) => manager.name).join(', ') || 'Not assigned';
  }

  statusLabel(status: ProjectStatus): string {
    return status.replaceAll('_', ' ').toLowerCase();
  }
}
