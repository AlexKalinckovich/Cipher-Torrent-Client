import { api } from './axiosClient.ts';
import type {
    TorrentDTO,
    TorrentEntity,
    TorrentIdentity,
    TorrentVerificationReport,
    ProgressUpdateRequest,
    StoreTorrent
} from '../types/model/models.ts'; // Adjust import path to your models file

export class TorrentService {

    /**
     * GET /torrents/
     * Fetches all torrents for the authenticated user_mapper.
     */
    public async getTorrents(): Promise<TorrentDTO[]> {
        const response = await api.get<TorrentDTO[]>('/torrents/');
        return response.data;
    }

    /**
     * POST /torrents/create
     * Uploads a new torrent_mapper file (multipart/form-data).
     */
    public async createTorrent(file: File): Promise<TorrentDTO> {
        const formData = new FormData();
        formData.append('torrent_file', file);

        const response = await api.post<TorrentDTO>('/torrents/create', formData, {
            headers: { 'Content-Type': 'multipart/form-data' }
        });
        return response.data;
    }

    /**
     * POST /torrents/verify
     * Verifies every signature embedded in an uploaded torrent file.
     */
    public async verifyTorrent(file: File): Promise<TorrentVerificationReport> {
        const formData = new FormData();
        formData.append('torrent_file', file);

        const response = await api.post<TorrentVerificationReport>('/torrents/verify', formData, {
            headers: { 'Content-Type': 'multipart/form-data' }
        });
        return response.data;
    }

    /**
     * POST /torrents/add
     * Adds an existing torrent_mapper to the user_mapper's list by identity (JSON body).
     */
    public async addTorrent(identity: TorrentIdentity): Promise<void> {
        await api.post('/torrents/add', identity);
    }

    /**
     * GET /torrents/info?info_hash=...&creator_pub_key=...
     * Fetches a specific torrent_mapper torrent_entity_mapper by identity (Query params).
     */
    public async getTorrentByIdentity(identity: TorrentIdentity): Promise<TorrentEntity> {
        const params = new URLSearchParams({
            info_hash: identity.info_hash,
            creator_pub_key: identity.creator_pub_key
        });
        const response = await api.get<TorrentEntity>(`/torrents/info?${params.toString()}`);
        return response.data;
    }

    /**
     * POST /torrents/pause
     * Pauses a torrent_mapper (JSON body).
     */
    public async pauseTorrent(identity: TorrentIdentity): Promise<void> {
        await api.post('/torrents/pause', identity);
    }

    /**
     * POST /torrents/resume
     * Resumes a torrent_mapper (JSON body).
     */
    public async resumeTorrent(identity: TorrentIdentity): Promise<void> {
        await api.post('/torrents/resume', identity);
    }

    /**
     * POST /torrents/progress
     * Updates the download progress of a torrent_mapper (JSON body).
     */
    public async updateProgress(identity: TorrentIdentity, progress: number): Promise<void> {
        const req: ProgressUpdateRequest = { ...identity, progress };
        await api.post('/torrents/progress', req);
    }

    /**
     * DELETE /torrents/
     * Removes a torrent_mapper from the CURRENT user_mapper's library only (JSON body).
     * Does NOT delete the shared MinIO object.
     * Note: Axios requires the `data` property to send a body in a DELETE request.
     */
    public async deleteTorrent(identity: TorrentIdentity): Promise<void> {
        await api.delete('/torrents/', { data: identity });
    }

    /**
     * DELETE /torrents/published
     * Deletes a published torrent_mapper from the store entirely: MinIO object + DB row
     * (cascades to all users' libraries).
     */
    public async deletePublishedTorrent(identity: TorrentIdentity): Promise<void> {
        await api.delete('/torrents/published', { data: identity });
    }

    /**
     * POST /torrents/sign
     * Signs a torrent_mapper using the user_mapper's DPKI keys (JSON body).
     */
    public async signTorrent(identity: TorrentIdentity): Promise<TorrentDTO> {
        const response = await api.post<TorrentDTO>('/torrents/sign', identity);
        return response.data;
    }

    public async downloadSignedTorrent(identity: TorrentIdentity): Promise<Blob> {
        const response = await api.post<Blob>('/torrents/download', identity, {
            responseType: 'blob'
        });
        return response.data;
    }

    /**
     * GET /torrents/store
     * Fetches all published torrents (name + creator public key) for the storefront.
     */
    public async getStoreTorrents(): Promise<StoreTorrent[]> {
        const response = await api.get<StoreTorrent[]>('/torrents/store');
        return response.data;
    }
}

export const torrentService = new TorrentService();
