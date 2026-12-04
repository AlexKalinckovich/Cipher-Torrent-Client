import React, { useMemo, useState, useDeferredValue, useCallback } from 'react';
import { Button, Empty, Spin, message, Input, Upload } from 'antd';
import { ArrowLeftOutlined, FolderOpenOutlined, SearchOutlined,SafetyCertificateOutlined,  UploadOutlined } from '@ant-design/icons';
import { useQueryClient } from '@tanstack/react-query';
import { useNavigate } from 'react-router-dom';
import { useStoreTorrents } from '@/hooks/useStoreTorrents.ts';
import { useAuth } from '@/AuthContext.tsx';
import type { StoreTorrent, TorrentDTO, TorrentIdentity } from '@/types/model/models.ts';
import { useAddTorrent, useCreateTorrent, useSignTorrent, useDeletePublishedTorrent, useDownloadSignedTorrent } from '@/hooks/useTorrents.ts';
import {
    pickDownloadFolder,
    getLastPickedFolder,
    type PickedFolder,
} from '@/api/folderPickerService.ts';
import { saveBlobAsFile } from '@/utils/downloadBlob.ts';
import { StoreCard } from './components/StoreCard/StoreCard';
import styles from './Storefront.module.css';

interface PreparedTorrent {
    torrent: StoreTorrent;
    searchText: string; 
    isOwn: boolean;
}

export const Storefront: React.FC = () => {
    const navigate = useNavigate();
    const queryClient = useQueryClient();
    const { user } = useAuth();
    const { data, isLoading, error } = useStoreTorrents();
    const { mutate: addTorrent, isPending: isAdding } = useAddTorrent();
    const { mutateAsync: createTorrent, isPending: isCreating } = useCreateTorrent();
    const { mutateAsync: signTorrent, isPending: isSigning } = useSignTorrent();
    const { mutate: deletePublished } = useDeletePublishedTorrent();
    const { mutate: downloadSignedTorrent } = useDownloadSignedTorrent();
    const [downloadingHash, setDownloadingHash] = React.useState<string | null>(null);
    const [deletingHash, setDeletingHash] = React.useState<string | null>(null);
    const [downloadingFileHash, setDownloadingFileHash] = React.useState<string | null>(null);
    const [downloadFolder, setDownloadFolder] = React.useState<PickedFolder | null>(null);
    const [pickingFolder, setPickingFolder] = React.useState<boolean>(false);

    React.useEffect(() => {
        void getLastPickedFolder().then((folder: PickedFolder | null) => {
            if (folder) {
                setDownloadFolder(folder);
            }
        });
    }, []);

    
    const [query, setQuery] = useState('');
    const deferredQuery = useDeferredValue(query);
    const isStale = query !== deferredQuery;

    
    const prepared = useMemo<PreparedTorrent[]>(() => {
        const items = data ?? [];
        return items.map((torrent) => ({
            torrent,
            searchText: `${torrent.name} ${torrent.creator_public_key}`.toLowerCase(),
            isOwn: user?.public_key === torrent.creator_public_key,
        }));
    }, [data, user?.public_key]);

    
    const results = useMemo<PreparedTorrent[]>(() => {
        const q = deferredQuery.trim().toLowerCase();
        if (!q) {
            return prepared;
        }
        return prepared.filter((it) => it.searchText.includes(q));
    }, [prepared, deferredQuery]);

    
    const handleChooseFolder = useCallback(async (): Promise<void> => {
        setPickingFolder(true);
        try {
            const folder: PickedFolder = await pickDownloadFolder();
            setDownloadFolder(folder);
            void message.success(`Download folder set to "${folder.name}"`);
        } catch (err) {
            if (err instanceof DOMException && err.name === 'AbortError') {
                return; 
            }
            const errorMessage = err instanceof Error ? err.message : 'Unknown error';
            void message.error(`Failed to choose folder: ${errorMessage}`);
        } finally {
            setPickingFolder(false);
        }
    }, []);

    const handleDownload = useCallback((torrent: StoreTorrent): void => {
        const identity: TorrentIdentity = {
            info_hash: torrent.info_hash,
            creator_pub_key: torrent.creator_public_key,
        };

        
        
        
        if (!downloadFolder) {
            void message.info('Please choose a download folder first');
            void handleChooseFolder();
            return;
        }

        setDownloadingHash(torrent.info_hash);
        addTorrent(identity, {
            onSuccess: (): void => {
                void message.success(`Added "${torrent.name}" to your downloads`);
                navigate('/dashboard');
            },
            onError: (error: Error): void => {
                void message.error(`Failed to download "${torrent.name}": ${error.message}`);
                setDownloadingHash(null);
            },
        });
    }, [addTorrent, navigate, downloadFolder, handleChooseFolder]);

    const handleDownloadFile = useCallback((torrent: StoreTorrent): void => {
        const identity: TorrentIdentity = {
            info_hash: torrent.info_hash,
            creator_pub_key: torrent.creator_public_key,
        };

        setDownloadingFileHash(torrent.info_hash);
        downloadSignedTorrent(identity, {
            onSuccess: (blob: Blob): void => {
                saveBlobAsFile(blob, `${torrent.info_hash}.torrent`);
                void message.success(`Downloaded "${torrent.name}" torrent file`);
                setDownloadingFileHash(null);
            },
            onError: (error: Error): void => {
                void message.error(`Failed to download "${torrent.name}" torrent file: ${error.message}`);
                setDownloadingFileHash(null);
            },
        });
    }, [downloadSignedTorrent]);

    const handleDelete = useCallback((torrent: StoreTorrent): void => {
        const identity: TorrentIdentity = {
            info_hash: torrent.info_hash,
            creator_pub_key: torrent.creator_public_key,
        };

        setDeletingHash(torrent.info_hash);
        deletePublished(identity, {
            onSuccess: (): void => {
                void message.success(`Deleted "${torrent.name}" from the store`);
                setDeletingHash(null);
            },
            onError: (error: Error): void => {
                void message.error(`Failed to delete "${torrent.name}": ${error.message}`);
                setDeletingHash(null);
            },
        });
    }, [deletePublished]);

    const handleUpload = useCallback(async (file: File): Promise<void> => {
        try {
            const created: TorrentDTO = await createTorrent(file);
            const identity: TorrentIdentity = {
                info_hash: created.info_hash,
                creator_pub_key: created.creator_public_key,
            };
            await signTorrent(identity);
            void message.success(`Uploaded and signed "${created.name}"`);
            void queryClient.invalidateQueries({ queryKey: ['store-torrents'] });
        } catch (err) {
            const errorMessage = err instanceof Error ? err.message : 'Unknown error';
            void message.error(`Failed to upload torrent: ${errorMessage}`);
        }
    }, [createTorrent, signTorrent, queryClient]);

    const handleOpenVerifier = useCallback((): void => {
        navigate('/verify');
    }, [navigate]);

    const renderTorrentContent = (): React.ReactNode => {
        if (prepared.length === 0) {
            return (
                <div className={styles.emptyState}>
                    <Empty description="No torrents published yet" />
                </div>
            );
        }

        if (results.length === 0) {
            return (
                <div className={styles.emptyState}>
                    <Empty description={`No torrents match "${query}"`} />
                </div>
            );
        }

        return (
            <div
                className={styles.grid}
                style={{ opacity: isStale ? 0.6 : 1, transition: 'opacity 150ms' }}
            >
                {results.map((item) => (
                    <StoreCard
                        key={`${item.torrent.info_hash}-${item.torrent.creator_public_key}`}
                        torrent={item.torrent}
                        isOwn={item.isOwn}
                        isLoading={
                            (isAdding && downloadingHash === item.torrent.info_hash) ||
                            downloadingHash === item.torrent.info_hash
                        }
                        isDeleting={deletingHash === item.torrent.info_hash}
                        isDownloadingFile={downloadingFileHash === item.torrent.info_hash}
                        onDownload={() => handleDownload(item.torrent)}
                        onDownloadFile={() => handleDownloadFile(item.torrent)}
                        onDelete={() => handleDelete(item.torrent)}
                    />
                ))}
            </div>
        );
    };

    if (isLoading) {
        return (
            <div className={styles.pageContainer}>
                <Spin size="large" />
            </div>
        );
    }

    if (error) {
        return (
            <div className={styles.pageContainer}>
                <Empty description={`Failed to load store: ${error.message}`} />
            </div>
        );
    }

    return (
        <div className={styles.pageContainer}>
            <div className={styles.backgroundBlob1} />
            <div className={styles.backgroundBlob2} />

            <div className={styles.header}>
                <Button
                    type="text"
                    icon={<ArrowLeftOutlined />}
                    onClick={() => navigate(-1)}
                >
                    Back
                </Button>
                <h1 className={styles.title}>Torrent Storefront</h1>
                <div className={styles.headerActions}>
                    <Button
                        icon={<SafetyCertificateOutlined />}
                        onClick={handleOpenVerifier}
                    >
                        Verify signatures
                    </Button>
                    <Button
                        icon={<FolderOpenOutlined />}
                        loading={pickingFolder}
                        onClick={handleChooseFolder}
                    >
                        {downloadFolder ? `Folder: ${downloadFolder.name}` : 'Choose download folder'}
                    </Button>
                    <Upload
                        accept=".torrent"
                        showUploadList={false}
                        customRequest={async ({ file }) => {
                            await handleUpload(file as File);
                        }}
                    >
                        <Button
                            type="primary"
                            icon={<UploadOutlined />}
                            loading={isCreating || isSigning}
                        >
                            Upload my torrent
                        </Button>
                    </Upload>
                </div>
            </div>

            <div className={styles.searchBar}>
                <Input
                    allowClear
                    size="large"
                    prefix={<SearchOutlined />}
                    placeholder="Search by torrent name or creator public key…"
                    value={query}
                    onChange={(e) => setQuery(e.target.value)}
                />
                {isStale && <span className={styles.searchHint}>Filtering…</span>}
            </div>

            {renderTorrentContent()}
        </div>
    );
};