import React, { useEffect, useState } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import { Spin, Alert } from 'antd';
import { userService } from '@/api/userService.ts';
import type { UserFull } from '@/types/model/models.ts';
import { ProfileView } from './ProfileView';
import styles from './common.module.css';

export const OtherUserProfile: React.FC = () => {
    const { publicKey } = useParams<{ publicKey: string }>();
    const navigate = useNavigate();
    const [user, setUser] = useState<UserFull | null>(null);
    const [isLoading, setIsLoading] = useState<boolean>(true);
    const [error, setError] = useState<string | null>(null);

    useEffect(() => {
        const fetchUserProfile = async () => {
            if (!publicKey) {
                setError('Public key is required');
                setIsLoading(false);
                return;
            }

            try {
                const fetchedUser = await userService.getUserByPublicKey(publicKey);
                setUser(fetchedUser);
                setError(null);
            } catch (err) {
                setError('Failed to load user_mapper profile');
                console.error('Error fetching user_mapper profile:', err);
            } finally {
                setIsLoading(false);
            }
        };

        void fetchUserProfile();
    }, [publicKey]);

    if (isLoading) {
        return (
            <div className={styles.pageContainer} style={{ display: 'flex', justifyContent: 'center', alignItems: 'center' }}>
                <Spin size="large" />
            </div>
        );
    }

    if (error || !user) {
        return (
            <div className={styles.pageContainer}>
                <Alert
                    title="Error"
                    description={error || 'User not found'}
                    type="error"
                    showIcon
                    action={
                        <button
                            onClick={() => navigate('/dashboard')}
                            style={{
                                background: 'none',
                                border: 'none',
                                color: '#1890ff',
                                cursor: 'pointer'
                            }}
                        >
                            Back to Dashboard
                        </button>
                    }
                />
            </div>
        );
    }

    return <ProfileView user={user} showPublicKey={false} showStoreButton={false} showRecentTorrents={false} />;
};
