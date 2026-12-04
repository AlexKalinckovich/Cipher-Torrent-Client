import React from 'react';
import { Spin } from 'antd';
import { useAuth } from '@/AuthContext.tsx';
import { ProfileView } from './ProfileView';
import styles from './common.module.css';

export const Profile: React.FC = () => {
    const { user, isLoading } = useAuth();

    if (isLoading) {
        return (
            <div className={styles.pageContainer} style={{ display: 'flex', justifyContent: 'center', alignItems: 'center' }}>
                <Spin size="large" />
            </div>
        );
    }

    if (!user) {
        return <div className={styles.pageContainer}>Please log in to view your profile.</div>;
    }

    return <ProfileView user={user} />;
};
