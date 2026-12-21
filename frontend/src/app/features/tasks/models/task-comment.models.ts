export interface TaskCommentAuthor {
  id: string;
  name: string;
  email: string;
}

export interface TaskComment {
  id: string;
  task_id: string;
  content: string;
  author: TaskCommentAuthor;
  created_at: string;
}

export interface TaskCommentListResponse {
  comments: TaskComment[];
}

export interface CreateTaskCommentRequest {
  content: string;
}
