import React from 'react';
import type { UserFull } from '@/types/model/models.ts';
import { ProfileLeftPanel } from './components/LeftPanel/ProfileLeftPanel';
import { ProfileRightPanel } from './components/RightPanel/ProfileRightPanel';
import styles from './common.module.css';

interface ProfileViewProps {
    user: UserFull;
    showPublicKey?: boolean;
    showStoreButton?: boolean;
    showRecentTorrents?: boolean;
}

export const ProfileView: React.FC<ProfileViewProps> = ({
    user,
    showPublicKey = true,
    showStoreButton = true,
    showRecentTorrents = true,
}) => (
    <div className={styles.pageContainer}>
        <div className={styles.backgroundBlob1} />
        <div className={styles.backgroundBlob2} />
        <div className={styles.mainGrid}>
            <ProfileLeftPanel user={user} showPublicKey={showPublicKey} showStoreButton={showStoreButton} />
            <ProfileRightPanel stats={user.stats} showRecentTorrents={showRecentTorrents} />
        </div>
    </div>
);
