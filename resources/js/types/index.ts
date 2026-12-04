export type Role = 'customer' | 'agent';
export type TicketStatus = 'open' | 'waiting_customer' | 'escalated' | 'closed';

export interface User {
    id: number;
    name: string;
    email: string;
    role: Role;
}

export interface Attachment {
    id: number;
    original_name: string;
    mime: string;
    size: number;
}

export interface Comment {
    id: number;
    body: string;
    created_at: string;
    user?: User;
    attachments?: Attachment[];
}

export interface Ticket {
    id: number;
    subject: string;
    status: TicketStatus;
    last_customer_msg_at: string;
    closed_at: string | null;
    created_at: string;
    updated_at: string;
    agent_id: number | null;
    customer?: User;
    agent?: User;
    comments?: Comment[];
}

export interface SharedProps {
    name: string;
    auth: { user: User | null };
    [key: string]: unknown;
}
