import { ChangeDetectionStrategy, Component, DestroyRef, computed, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { FormBuilder, ReactiveFormsModule, Validators } from '@angular/forms';
import { ActivatedRoute, Router, RouterLink } from '@angular/router';
import { catchError, finalize, map, of, switchMap } from 'rxjs';
import { getApiErrorMessage } from '../../../../shared/utils/api-error-message';
import { ProjectsApiService } from '../../../projects/data/projects-api.service';
import type { Project, ProjectListQuery, ProjectMember } from '../../../projects/models/project.models';
import { TaskApiService } from '../../data/task-api.service';
import type { CreateTaskRequest, TaskPriority, UpdateTaskRequest } from '../../models/task.models';

interface TaskFormValue {
  project_id: string;
  assigned_user_id: string;
  title: string;
  description: string;
  priority: TaskPriority;
  due_date: string;
}

@Component({
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [ReactiveFormsModule, RouterLink],
  selector: 'app-task-form-page',
  styleUrl: './task-form-page.component.scss',
  templateUrl: './task-form-page.component.html',
})
export class TaskFormPageComponent {
  private readonly destroyRef = inject(DestroyRef);
  private readonly formBuilder = inject(FormBuilder);
  private readonly projectsApi = inject(ProjectsApiService);
  private readonly route = inject(ActivatedRoute);
  private readonly router = inject(Router);
  private readonly tasksApi = inject(TaskApiService);

  protected readonly taskId = this.route.snapshot.paramMap.get('taskId');
  protected readonly editing = computed(() => this.taskId !== null);
  protected readonly taskLoaded = signal(false);
  protected readonly projectName = signal('');
  protected readonly projects = signal<Project[]>([]);
  protected readonly projectMembers = signal<ProjectMember[]>([]);
  protected readonly loading = signal(false);
  protected readonly projectsLoading = signal(false);
  protected readonly membersLoading = signal(false);
  protected readonly submitting = signal(false);
  protected readonly errorMessage = signal<string | null>(null);
  protected readonly projectError = signal<string | null>(null);
  protected readonly memberError = signal<string | null>(null);
  protected readonly form = this.formBuilder.nonNullable.group({
    project_id: ['', Validators.required],
    assigned_user_id: [''],
    title: ['', [Validators.required, Validators.pattern(/\S/), Validators.maxLength(250)]],
    description: ['', Validators.maxLength(10000)],
    priority: ['MEDIUM' as TaskPriority, Validators.required],
    due_date: [''],
  });

  constructor() {
    if (this.taskId) {
      this.loadTask(this.taskId);
    } else {
      this.listenForProjectChanges();
      this.loadProjects();
    }
  }

  retryProjects(): void {
    this.loadProjects();
  }

  submit(): void {
    if (this.form.invalid) {
      this.form.markAllAsTouched();
      return;
    }
    const values = this.form.getRawValue();
    this.submitting.set(true);
    this.errorMessage.set(null);
    const request$ = this.taskId
      ? this.tasksApi.updateTask(this.taskId, this.toUpdateRequest(values))
      : this.tasksApi.createTask(this.toCreateRequest(values));
    request$
      .pipe(
        takeUntilDestroyed(this.destroyRef),
        finalize(() => this.submitting.set(false)),
      )
      .subscribe({
        next: ({ task }) =>
          void this.router.navigate(['/tasks', task.id], {
            queryParams: { [this.taskId ? 'updated' : 'created']: 'true' },
          }),
        error: (error: unknown) => this.errorMessage.set(getApiErrorMessage(error)),
      });
  }

  retryTask(): void {
    if (this.taskId) {
      this.loadTask(this.taskId);
    }
  }

  private loadProjects(): void {
    const query: ProjectListQuery = {
      sort_by: 'name',
      sort_order: 'asc',
      page: 1,
      page_size: 100,
    };
    this.projectsLoading.set(true);
    this.projectError.set(null);
    this.projectsApi
      .listProjects(query)
      .pipe(
        takeUntilDestroyed(this.destroyRef),
        finalize(() => this.projectsLoading.set(false)),
      )
      .subscribe({
        next: (response) => this.projects.set(response.projects),
        error: (error: unknown) => this.projectError.set(getApiErrorMessage(error)),
      });
  }

  private listenForProjectChanges(): void {
    this.form.controls.project_id.valueChanges
      .pipe(
        switchMap((projectId) => {
          this.form.controls.assigned_user_id.setValue('');
          this.projectMembers.set([]);
          this.memberError.set(null);
          if (!projectId) {
            this.membersLoading.set(false);
            return of([] as ProjectMember[]);
          }
          this.membersLoading.set(true);
          return this.projectsApi.listMembers(projectId, 1, 100).pipe(
            map((response) => response.members),
            catchError((error: unknown) => {
              this.memberError.set(getApiErrorMessage(error));
              return of([] as ProjectMember[]);
            }),
            finalize(() => this.membersLoading.set(false)),
          );
        }),
        takeUntilDestroyed(this.destroyRef),
      )
      .subscribe((members) => this.projectMembers.set(members));
  }

  private loadTask(taskId: string): void {
    this.loading.set(true);
    this.errorMessage.set(null);
    this.tasksApi
      .getTask(taskId)
      .pipe(
        takeUntilDestroyed(this.destroyRef),
        finalize(() => this.loading.set(false)),
      )
      .subscribe({
        next: ({ task }) => {
          this.form.patchValue({
            project_id: task.project_id,
            title: task.title,
            description: task.description,
            priority: task.priority,
            due_date: task.due_date ?? '',
          });
          this.taskLoaded.set(true);
          this.projectsApi
            .getProject(task.project_id)
            .pipe(takeUntilDestroyed(this.destroyRef))
            .subscribe({
              next: ({ project }) => this.projectName.set(project.name),
              error: (error: unknown) => this.projectError.set(getApiErrorMessage(error)),
            });
        },
        error: (error: unknown) => this.errorMessage.set(getApiErrorMessage(error)),
      });
  }

  private toCreateRequest(values: TaskFormValue): CreateTaskRequest {
    return {
      project_id: values.project_id,
      title: values.title.trim(),
      description: values.description.trim(),
      priority: values.priority,
      due_date: values.due_date || undefined,
      assigned_user_id: values.assigned_user_id || undefined,
    };
  }

  private toUpdateRequest(values: TaskFormValue): UpdateTaskRequest {
    return {
      title: values.title.trim(),
      description: values.description.trim(),
      priority: values.priority,
      due_date: values.due_date || undefined,
    };
  }
}
