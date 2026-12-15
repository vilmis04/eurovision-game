interface GroupSummary {
    id: number;
    name: string;
    memberCount: number;
    members: string[];
}

interface GroupHeader {
    id: number;
    name: string;
}

export interface GroupsPageProps {
    groups: GroupSummary[];
}

export interface GroupPageProps {
    group: GroupHeader;
    members: string[];
    isOwner: boolean;
    inviteUrl: string | null;
}

export interface JoinGroupPageProps {
    group: GroupHeader;
    isMember: boolean;
}
