import { DatePipe } from '@angular/common';
import { ChangeDetectionStrategy, Component, DestroyRef, computed, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { AbstractControl, FormBuilder, ReactiveFormsModule, ValidationErrors, ValidatorFn } from '@angular/forms';
import { ActivatedRoute, RouterLink } from '@angular/router';
import { EMPTY, Subject, catchError, finalize, of, switchMap, timer } from 'rxjs';
import { AuthService } from '../../../../core/auth/auth.service';
import { getApiErrorMessage } from '../../../../shared/utils/api-error-message';
import { ProjectsApiService } from '../../../projects/data/projects-api.service';
import type { Project, ProjectListQuery, ProjectMember } from '../../../projects/models/project.models';
import { TaskApiService } from '../../data/task-api.service';
import type { Task, TaskListQuery, TaskPriority, TaskStatus } from '../../models/task.models';

const dueDateRangeValidator: ValidatorFn = (control: AbstractControl): ValidationErrors | null => {
  const dueAfterValue: unknown = control.get('due_after')?.value;
  const dueBeforeValue: unknown = control.get('due_before')?.value;
  const dueAfter = typeof dueAfterValue === 'string' ? dueAfterValue : '';
  const dueBefore = typeof dueBeforeValue === 'string' ? dueBeforeValue : '';
  return dueAfter && dueBefore && dueAfter > dueBefore ? { invalidDueDateRange: true } : null;
};

const taskSortOptions = {
  'updated-desc': { sort_by: 'updated_at', sort_order: 'desc' },
  'updated-asc': { sort_by: 'updated_at', sort_order: 'asc' },
  'due-desc': { sort_by: 'due_date', sort_order: 'desc' },
  'due-asc': { sort_by: 'due_date', sort_order: 'asc' },
  'title-asc': { sort_by: 'title', sort_order: 'asc' },
  'title-desc': { sort_by: 'title', sort_order: 'desc' },
  'created-desc': { sort_by: 'created_at', sort_order: 'desc' },
  'created-asc': { sort_by: 'created_at', sort_order: 'asc' },
  'status-asc': { sort_by: 'status', sort_order: 'asc' },
  'status-desc': { sort_by: 'status', sort_order: 'desc' },
  'priority-desc': { sort_by: 'priority', sort_order: 'desc' },
  'priority-asc': { sort_by: 'priority', sort_order: 'asc' },
} as const satisfies Record<string, Pick<TaskListQuery, 'sort_by' | 'sort_order'>>;

type TaskSortOption = keyof typeof taskSortOptions;

@Component({
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [DatePipe, ReactiveFormsModule, RouterLink],
  selector: 'app-tasks-page',
  styleUrl: './tasks-page.component.scss',
  templateUrl: './tasks-page.component.html',
})
export class TasksPageComponent {
  private readonly auth = inject(AuthService);
  private readonly destroyRef = inject(DestroyRef);
  private readonly formBuilder = inject(FormBuilder);
  private readonly projectsApi = inject(ProjectsApiService);
  private readonly route = inject(ActivatedRoute);
  private readonly tasksApi = inject(TaskApiService);
  private readonly taskListRequests = new Subject<{ page: number; delay: number }>();

  protected readonly tasks = signal<Task[]>([]);
  protected readonly projects = signal<Project[]>([]);
  protected readonly assignees = signal<ProjectMember[]>([]);
  protected readonly total = signal(0);
  protected readonly page = signal(1);
  protected readonly pageSize = 10;
  protected readonly loading = signal(false);
  protected readonly projectsLoading = signal(false);
  protected readonly assigneesLoading = signal(false);
  protected readonly errorMessage = signal<string | null>(null);
  protected readonly projectsError = signal<string | null>(null);
  protected readonly assigneesError = signal<string | null>(null);
  protected readonly successMessage = signal<string | null>(null);
  protected readonly canManage = computed(() => {
    const role = this.auth.currentUser()?.role;
    return role === 'ORGANIZATION_ADMIN' || role === 'PROJECT_MANAGER';
  });
  protected readonly pageCount = computed(() => Math.max(1, Math.ceil(this.total() / this.pageSize)));
  protected readonly filters = this.formBuilder.nonNullable.group(
    {
      q: [''],
      project_id: [''],
      status: [''],
      priority: [''],
      assigned_user_id: [''],
      due_after: [''],
      due_before: [''],
      sort: this.formBuilder.nonNullable.control<TaskSortOption>('updated-desc'),
    },
    { validators: dueDateRangeValidator },
  );

  constructor() {
    if (this.route.snapshot.queryParamMap.get('deleted') === 'true') {
      this.successMessage.set('The task was deleted.');
    }
    this.loadProjects();
    this.taskListRequests
      .pipe(
        switchMap(({ page, delay }) => {
          this.loading.set(true);
          this.errorMessage.set(null);
          return (delay > 0 ? timer(delay) : of(0)).pipe(
            switchMap(() => {
              if (!this.filters.valid) {
                this.filters.markAllAsTouched();
                return EMPTY;
              }
              return this.tasksApi.listTasks(this.createTaskListQuery(page));
            }),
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
          this.tasks.set(response.tasks);
          this.total.set(response.total);
          this.page.set(response.page);
        },
      });
    this.filters.valueChanges
      .pipe(takeUntilDestroyed(this.destroyRef))
      .subscribe(() => this.taskListRequests.next({ page: 1, delay: 450 }));
    this.loadTasks();
  }

  onProjectFilterChange(): void {
    const projectId = this.filters.controls.project_id.value;
    this.filters.controls.assigned_user_id.setValue('');
    this.assignees.set([]);
    this.assigneesError.set(null);
    if (projectId && this.canManage()) {
      this.loadProjectMembers(projectId);
    }
  }

  loadTasks(page = this.page()): void {
    this.taskListRequests.next({ page, delay: 0 });
  }

  private createTaskListQuery(page: number): TaskListQuery {
    const values = this.filters.getRawValue();
    const sort = taskSortOptions[values.sort];
    return {
      q: values.q.trim() || undefined,
      project_id: values.project_id || undefined,
      status: (values.status || undefined) as TaskStatus | undefined,
      priority: (values.priority || undefined) as TaskPriority | undefined,
      assigned_user_id: values.assigned_user_id || undefined,
      due_after: values.due_after || undefined,
      due_before: values.due_before || undefined,
      sort_by: sort.sort_by,
      sort_order: sort.sort_order,
      page,
      page_size: this.pageSize,
    };
  }

  changePage(page: number): void {
    if (page >= 1 && page <= this.pageCount() && page !== this.page()) {
      this.loadTasks(page);
    }
  }

  hasActiveFilters(): boolean {
    const { q, project_id, status, priority, assigned_user_id, due_after, due_before } = this.filters.getRawValue();
    return Boolean(q.trim() || project_id || status || priority || assigned_user_id || due_after || due_before);
  }

  clearFilters(): void {
    this.assignees.set([]);
    this.assigneesError.set(null);
    this.filters.reset({
      q: '',
      project_id: '',
      status: '',
      priority: '',
      assigned_user_id: '',
      due_after: '',
      due_before: '',
      sort: 'updated-desc',
    });
  }

  taskStatusLabel(status: TaskStatus): string {
    return status.replaceAll('_', ' ').toLowerCase();
  }

  projectName(projectId: string): string {
    return this.projects().find((project) => project.id === projectId)?.name ?? 'Project';
  }

  private loadProjects(): void {
    const query: ProjectListQuery = {
      sort_by: 'name',
      sort_order: 'asc',
      page: 1,
      page_size: 100,
    };
    this.projectsLoading.set(true);
    this.projectsApi
      .listProjects(query)
      .pipe(
        takeUntilDestroyed(this.destroyRef),
        finalize(() => this.projectsLoading.set(false)),
      )
      .subscribe({
        next: (response) => this.projects.set(response.projects),
        error: (error: unknown) => this.projectsError.set(getApiErrorMessage(error)),
      });
  }

  private loadProjectMembers(projectId: string): void {
    this.assigneesLoading.set(true);
    this.projectsApi
      .listMembers(projectId, 1, 100)
      .pipe(
        takeUntilDestroyed(this.destroyRef),
        finalize(() => this.assigneesLoading.set(false)),
      )
      .subscribe({
        next: (response) => this.assignees.set(response.members),
        error: (error: unknown) => this.assigneesError.set(getApiErrorMessage(error)),
      });
  }
}
