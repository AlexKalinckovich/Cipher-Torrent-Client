import React from 'react';
import type { StatItem } from '@/features/profile/types/profileTypes';
import styles from './StatsChart.module.css';

export type ValueFormatter = (value: number) => string;

interface ProfileLegendProps {
    items: StatItem[];
    formatValue: ValueFormatter;
}

export const ProfileLegend: React.FC<ProfileLegendProps> = ({ items, formatValue }) => (
    <div className={styles.legendSection}>
        {items.map((item: StatItem) => (
            <div key={item.name} className={styles.legendItem}>
                <div className={styles.colorDot} style={{ backgroundColor: item.color }} />
                <span className={styles.legendName}>{item.name}</span>
                <span className={styles.legendVal}>{formatValue(item.value)}</span>
            </div>
        ))}
    </div>
);
