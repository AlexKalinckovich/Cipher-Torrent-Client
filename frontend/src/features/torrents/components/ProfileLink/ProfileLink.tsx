import React, { useCallback, memo } from 'react';
import { useNavigate } from 'react-router-dom';
import { SafetyCertificateOutlined, UserOutlined } from '@ant-design/icons';
import styles from './ProfileLink.module.css';

const ProfileLinkComponent: React.FC = () => {
    const navigate = useNavigate();

    const handleNavigateProfile = useCallback((): void => {
        navigate('/profile');
    }, [navigate]);

    const handleNavigateVerifier = useCallback((): void => {
        navigate('/verify');
    }, [navigate]);

    return (
        <div className={styles.container}>
            <button type="button" className={styles.btn} onClick={handleNavigateVerifier}>
                <SafetyCertificateOutlined /> Verify
            </button>
            <button type="button" className={styles.btn} onClick={handleNavigateProfile}>
                <UserOutlined /> Profile
            </button>
        </div>
    );
};

export const ProfileLink = memo(ProfileLinkComponent);
