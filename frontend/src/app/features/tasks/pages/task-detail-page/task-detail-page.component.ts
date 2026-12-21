import { DatePipe } from '@angular/common';
import { ChangeDetectionStrategy, Component, DestroyRef, computed, inject, signal } from '@angular/core';
import { takeUntilDestroyed } from '@angular/core/rxjs-interop';
import { FormBuilder, ReactiveFormsModule } from '@angular/forms';
import { ActivatedRoute, Router, RouterLink } from '@angular/router';
import { forkJoin, finalize, of, switchMap } from 'rxjs';
import { AuthService } from '../../../../core/auth/auth.service';
import { getApiErrorMessage } from '../../../../shared/utils/api-error-message';
import { ProjectsApiService } from '../../../projects/data/projects-api.service';
import type { Project, ProjectMember } from '../../../projects/models/project.models';
import { TaskApiService } from '../../data/task-api.service';
import type { Task, TaskStatus, WritableTaskStatus } from '../../models/task.models';

@Component({
  changeDetection: ChangeDetectionStrategy.OnPush,
  imports: [DatePipe, ReactiveFormsModule, RouterLink],
  selector: 'app-task-detail-page',
  styleUrl: './task-detail-page.component.scss',
  templateUrl: './task-detail-page.component.html',
})
export class TaskDetailPageComponent {
  private readonly auth = inject(AuthService);
  private readonly destroyRef = inject(DestroyRef);
  private readonly formBuilder = inject(FormBuilder);
  private readonly projectsApi = inject(ProjectsApiService);
  private readonly route = inject(ActivatedRoute);
  private readonly router = inject(Router);
  private readonly tasksApi = inject(TaskApiService);
  private readonly taskId = this.route.snapshot.paramMap.get('taskId');

  protected readonly task = signal<Task | null>(null);
  protected readonly project = signal<Project | null>(null);
  protected readonly projectMembers = signal<ProjectMember[]>([]);
  protected readonly loading = signal(false);
  protected readonly membersLoading = signal(false);
  protected readonly deleting = signal(false);
  protected readonly statusSubmitting = signal(false);
  protected readonly assignmentSubmitting = signal(false);
  protected readonly errorMessage = signal<string | null>(null);
  protected readonly mutationError = signal<string | null>(null);
  protected readonly successMessage = signal<string | null>(null);
  protected readonly canManage = computed(() => {
    const role = this.auth.currentUser()?.role;
    return role === 'ORGANIZATION_ADMIN' || role === 'PROJECT_MANAGER';
  });
  protected readonly allowedStatuses = computed<WritableTaskStatus[]>(() => {
    const currentStatus = this.task()?.status;
    if (!currentStatus) {
      return [];
    }
    if (this.canManage()) {
      return ['TODO', 'IN_PROGRESS', 'REVIEW', 'COMPLETED'];
    }
    switch (currentStatus) {
      case 'TODO':
        return ['IN_PROGRESS'];
      case 'IN_PROGRESS':
        return ['REVIEW'];
      case 'REVIEW':
      case 'BLOCKED':
        return ['IN_PROGRESS'];
      default:
        return [];
    }
  });
  protected readonly statusForm = this.formBuilder.nonNullable.group({ status: ['TODO' as TaskStatus] });
  protected readonly assignmentForm = this.formBuilder.nonNullable.group({ assigned_user_id: [''] });

  constructor() {
    const queryParams = this.route.snapshot.queryParamMap;
    if (queryParams.get('created') === 'true') {
      this.successMessage.set('Task created.');
    } else if (queryParams.get('updated') === 'true') {
      this.successMessage.set('Task updated.');
    }
    this.loadTask();
  }

  loadTask(): void {
    if (!this.taskId) {
      this.errorMessage.set('Task identifier is missing.');
      return;
    }
    this.loading.set(true);
    this.errorMessage.set(null);
    this.tasksApi
      .getTask(this.taskId)
      .pipe(
        switchMap(({ task }) =>
          forkJoin({
            task: of(task),
            project: this.projectsApi.getProject(task.project_id),
            members: this.projectsApi.listMembers(task.project_id, 1, 100),
          }),
        ),
        takeUntilDestroyed(this.destroyRef),
        finalize(() => this.loading.set(false)),
      )
      .subscribe({
        next: ({ task: currentTask, project, members }) => {
          this.task.set(currentTask);
          this.project.set(project.project);
          this.projectMembers.set(members.members);
          this.statusForm.controls.status.setValue(currentTask.status);
          this.assignmentForm.controls.assigned_user_id.setValue(currentTask.assigned_user_id ?? '');
        },
        error: (error: unknown) => this.errorMessage.set(getApiErrorMessage(error)),
      });
  }

  updateStatus(): void {
    const task = this.task();
    const nextStatus = this.statusForm.controls.status.value;
    const allowedStatus = this.allowedStatuses().find((status) => status === nextStatus);
    if (!this.taskId || !task || !allowedStatus || nextStatus === task.status) {
      return;
    }
    this.statusSubmitting.set(true);
    this.mutationError.set(null);
    this.successMessage.set(null);
    this.tasksApi
      .updateTaskStatus(this.taskId, { status: allowedStatus })
      .pipe(
        takeUntilDestroyed(this.destroyRef),
        finalize(() => this.statusSubmitting.set(false)),
      )
      .subscribe({
        next: ({ task: updatedTask }) => {
          this.task.set(updatedTask);
          this.statusForm.controls.status.setValue(updatedTask.status);
          this.successMessage.set('Task status updated.');
        },
        error: (error: unknown) => this.mutationError.set(getApiErrorMessage(error)),
      });
  }

  assignTask(): void {
    const task = this.task();
    const assignedUserId = this.assignmentForm.controls.assigned_user_id.value;
    if (!this.taskId || !assignedUserId || assignedUserId === task?.assigned_user_id) {
      return;
    }
    this.assignmentSubmitting.set(true);
    this.mutationError.set(null);
    this.successMessage.set(null);
    this.tasksApi
      .assignTask(this.taskId, assignedUserId)
      .pipe(
        takeUntilDestroyed(this.destroyRef),
        finalize(() => this.assignmentSubmitting.set(false)),
      )
      .subscribe({
        next: ({ task: updatedTask }) => {
          this.task.set(updatedTask);
          this.assignmentForm.controls.assigned_user_id.setValue(updatedTask.assigned_user_id ?? '');
          this.successMessage.set('Task assignee updated.');
        },
        error: (error: unknown) => this.mutationError.set(getApiErrorMessage(error)),
      });
  }

  deleteTask(): void {
    if (
      !this.taskId ||
      !window.confirm(
        'Delete this task? This cannot be undone, and tasks with comments or attachments cannot be deleted.',
      )
    ) {
      return;
    }
    this.deleting.set(true);
    this.mutationError.set(null);
    this.tasksApi
      .deleteTask(this.taskId)
      .pipe(
        takeUntilDestroyed(this.destroyRef),
        finalize(() => this.deleting.set(false)),
      )
      .subscribe({
        next: () => void this.router.navigate(['/tasks'], { queryParams: { deleted: 'true' } }),
        error: (error: unknown) => this.mutationError.set(getApiErrorMessage(error)),
      });
  }

  statusLabel(status: TaskStatus): string {
    return status.replaceAll('_', ' ').toLowerCase();
  }

  currentAssigneeIsInactive(task: Task): boolean {
    return (
      task.assigned_user_id !== undefined &&
      !this.projectMembers().some((member) => member.user.id === task.assigned_user_id)
    );
  }
}
