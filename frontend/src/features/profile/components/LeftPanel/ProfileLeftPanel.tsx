import React, { useState, useCallback } from 'react';
import { EyeOutlined, EyeInvisibleOutlined, AppstoreOutlined } from '@ant-design/icons';
import { useNavigate } from 'react-router-dom';
import { formatDate } from '@/features/profile/utils/profileUtils';
import type { UserFull } from '@/types/model/models.ts';
import styles from './LeftPanel.module.css';

interface InfoBlockProps {
    label: string;
    value: string;
}

export const InfoBlock: React.FC<InfoBlockProps> = ({ label, value }) => (
    <div className={styles.infoBlock}>
        <span className={styles.infoLabel}>{label}</span>
        <div className={styles.infoValue}>{value}</div>
    </div>
);

interface PublicKeyBlockProps {
    publicKey: string;
}

export const PublicKeyBlock: React.FC<PublicKeyBlockProps> = ({ publicKey }) => {
    const [isVisible, setIsVisible] = useState<boolean>(false);
    const toggleVisibility = useCallback(() => {
        setIsVisible((prev: boolean): boolean => {
            return !prev;
        });
    }, []);
    const displayClass: string = isVisible ? styles.keyTextVisible : styles.keyTextBlurred;
    const icon = isVisible ? <EyeInvisibleOutlined className={styles.keyIcon} /> : <EyeOutlined className={styles.keyIcon} />;
    return (
        <div className={styles.infoBlock}>
            <span className={styles.infoLabel}>Public Key (Peer ID)</span>
            <div className={styles.infoValue}>
                <button
                    type="button"
                    className={styles.keyContainer}
                    onClick={toggleVisibility}
                    aria-pressed={isVisible}
                >
                    <span className={displayClass}>{publicKey}</span>
                    {icon}
                </button>
            </div>
        </div>
    );
};

interface ProfileLeftPanelProps {
    user: UserFull;
    showPublicKey?: boolean;
    showStoreButton?: boolean;
}

export const ProfileLeftPanel: React.FC<ProfileLeftPanelProps> = ({
    user,
    showPublicKey = true,
    showStoreButton = true,
}) => {
    const navigate = useNavigate();

    const handleOpenStore = useCallback((): void => {
        navigate('/store');
    }, [navigate]);

    return (
        <div className={styles.leftPanel}>
            <div className={styles.avatarRing}>
                <img src="/favicon.svg" alt="Avatar" className={styles.avatarImage} />
            </div>
            <InfoBlock label="Nickname" value={user.nickname} />
            {showPublicKey && <PublicKeyBlock publicKey={user.public_key} />}
            <InfoBlock label="Created At" value={formatDate(user.created_at)} />
            <InfoBlock label="Role" value={user.role ?? 'user'} />
            {showStoreButton && (
                <button
                    type="button"
                    className={styles.storeButton}
                    onClick={handleOpenStore}
                >
                    <AppstoreOutlined />
                    <span>View Torrent Catalog</span>
                </button>
            )}
        </div>
    );
};
