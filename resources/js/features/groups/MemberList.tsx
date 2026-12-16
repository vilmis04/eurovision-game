import { Box, Typography } from '@mui/material';
import { type Ref, useRef } from 'react';
import { styles } from './MemberList.styles';
import { useIntersectionObserver } from './useIntersectionObserver';

interface MemberListProps {
    groupName: string;
    members: string[];
    titleRef: Ref<HTMLHeadingElement>;
}

const DIVIDER_OPACITY_ADJUSTMENT = 0.4;
const MEMBER_ROW_SELECTOR = '[data-member-row]';

const clampOpacity = (opacity: number) => Math.min(Math.max(opacity, 0), 1);

/** Rows in the lower half of the list fade in as they scroll into view. */
const fadeMemberRow = (entry: IntersectionObserverEntry) => {
    const { target, intersectionRatio, boundingClientRect } = entry;
    if (!(target instanceof HTMLElement) || boundingClientRect.y <= window.innerHeight / 2) {
        return;
    }

    target.style.opacity = String(intersectionRatio + DIVIDER_OPACITY_ADJUSTMENT);
    if (target.firstElementChild instanceof HTMLElement) {
        target.firstElementChild.style.opacity = String(clampOpacity((intersectionRatio - 0.3) / 0.7));
    }
};

export const MemberList = ({ groupName, members, titleRef }: MemberListProps) => {
    const listRef = useRef<HTMLDivElement>(null);

    useIntersectionObserver({
        onIntersect: fadeMemberRow,
        getRoot: () => listRef.current,
        getObservedElements: () => Array.from(listRef.current?.querySelectorAll(MEMBER_ROW_SELECTOR) ?? []),
    });

    return (
        <Box sx={styles.groupMembers} ref={listRef}>
            <Typography variant="h1" sx={styles.title} ref={titleRef}>
                {groupName}
            </Typography>
            {members.map((member) => (
                <Box key={member} sx={styles.memberRow} data-member-row>
                    <Typography variant="body1" sx={styles.memberName}>
                        {member}
                    </Typography>
                </Box>
            ))}
        </Box>
    );
};
