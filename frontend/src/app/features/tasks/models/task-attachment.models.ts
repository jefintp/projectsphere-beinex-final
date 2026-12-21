export interface TaskAttachmentUploader {
  id: string;
  name: string;
  email: string;
}

export interface TaskAttachment {
  id: string;
  task_id: string;
  original_filename: string;
  content_type: string;
  size_bytes: number;
  uploaded_by: TaskAttachmentUploader;
  created_at: string;
}

export interface TaskAttachmentListResponse {
  attachments: TaskAttachment[];
}

export interface TaskAttachmentEnvelope {
  attachment: TaskAttachment;
}
