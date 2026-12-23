import { DatePipe } from '@angular/common';
import { ChangeDetectionStrategy, Component, DestroyRef, computed, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { FormBuilder, ReactiveFormsModule } from '@angular/forms';
import { RouterLink } from '@angular/router';
import { EMPTY, Subject, catchError, finalize, of, switchMap, timer } from 'rxjs';
import { AuthService } from '../../../../core/auth/auth.service';
import { getApiErrorMessage } from '../../../../shared/utils/api-error-message';
import { ProjectsApiService } from '../../data/projects-api.service';
import type { Project, ProjectListQuery, ProjectPriority, ProjectStatus } from '../../models/project.models';

const projectSortOptions = {
  'updated-desc': { sort_by: 'updated_at', sort_order: 'desc' },
  'updated-asc': { sort_by: 'updated_at', sort_order: 'asc' },
  'name-asc': { sort_by: 'name', sort_order: 'asc' },
  'name-desc': { sort_by: 'name', sort_order: 'desc' },
  'created-desc': { sort_by: 'created_at', sort_order: 'desc' },
  'created-asc': { sort_by: 'created_at', sort_order: 'asc' },
  'start-date-asc': { sort_by: 'start_date', sort_order: 'asc' },
  'start-date-desc': { sort_by: 'start_date', sort_order: 'desc' },
  'priority-desc': { sort_by: 'priority', sort_order: 'desc' },
  'priority-asc': { sort_by: 'priority', sort_order: 'asc' },
} as const satisfies Record<string, Pick<ProjectListQuery, 'sort_by' | 'sort_order'>>;

type ProjectSortOption = keyof typeof projectSortOptions;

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
  private readonly listRequests = new Subject<{ page: number; delay: number }>();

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
  protected readonly organizationName = computed(
    () => this.auth.currentUser()?.organization_name || 'your organization',
  );
  protected readonly pageCount = computed(() => Math.max(1, Math.ceil(this.total() / this.pageSize)));
  protected readonly filters = this.formBuilder.nonNullable.group({
    q: [''],
    status: [''],
    priority: [''],
    sort: this.formBuilder.nonNullable.control<ProjectSortOption>('updated-desc'),
  });

  constructor() {
    this.listRequests
      .pipe(
        switchMap(({ page, delay }) => {
          this.loading.set(true);
          this.errorMessage.set(null);
          return (delay > 0 ? timer(delay) : of(0)).pipe(
            switchMap(() => this.api.listProjects(this.createListQuery(page))),
            catchError((error: unknown) => {
              this.errorMessage.set(getApiErrorMessage(error));
              return EMPTY;
            }),
            finalize(() => this.loading.set(false)),
          );
        }),
        takeUntilDestroyed(this.destroyRef),
      )
      .subscribe({
        next: (response) => {
          this.projects.set(response.projects);
          this.total.set(response.total);
          this.page.set(response.page);
        },
      });
    this.filters.valueChanges
      .pipe(takeUntilDestroyed(this.destroyRef))
      .subscribe(() => this.listRequests.next({ page: 1, delay: 450 }));
    this.loadProjects();
  }

  loadProjects(page = this.page(), preserveSuccess = false): void {
    this.listRequests.next({ page, delay: 0 });
    if (!preserveSuccess) {
      this.successMessage.set(null);
    }
  }

  private createListQuery(page: number): ProjectListQuery {
    const values = this.filters.getRawValue();
    const sort = projectSortOptions[values.sort];
    return {
      q: values.q.trim() || undefined,
      status: (values.status || undefined) as ProjectStatus | undefined,
      priority: (values.priority || undefined) as ProjectPriority | undefined,
      sort_by: sort.sort_by,
      sort_order: sort.sort_order,
      page,
      page_size: this.pageSize,
    };
  }

  hasActiveFilters(): boolean {
    const { q, status, priority } = this.filters.getRawValue();
    return Boolean(q.trim() || status || priority);
  }

  clearFilters(): void {
    this.filters.reset({
      q: '',
      status: '',
      priority: '',
      sort: 'updated-desc',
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
