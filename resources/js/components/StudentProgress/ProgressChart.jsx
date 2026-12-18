import { CartesianGrid, Line, LineChart, ResponsiveContainer, Tooltip, XAxis, YAxis } from 'recharts';
import { formatDayMonth } from '@/utils/formatDate';
import { formatPercent } from '@/utils/grading';

function ChartTooltip({ active, payload }) {
    if (!active || !payload?.length) {
        return null;
    }

    const point = payload[0].payload;

    return (
        <div className="progress-chart-tooltip">
            <strong>{point.title}</strong>
            <span>
                Оцінка {point.grade_12} · {formatPercent(point.percent)} · {formatDayMonth(point.graded_at)}
            </span>
        </div>
    );
}

/**
 * Оцінки в часі. Окремий модуль: `recharts` важкий, і вантажиться лише там,
 * де графік справді показують.
 */
export default function ProgressChart({ timeline }) {
    const data = timeline.map((point, index) => ({ ...point, index: index + 1 }));

    return (
        <div className="progress-chart">
            <ResponsiveContainer height="100%" width="100%">
                {/* Зміст графіка вже в підписі `figure` і в списку завдань нижче, тож
                    власна клавіатурна навігація recharts була б зайвою зупинкою Tab. */}
                <LineChart
                    accessibilityLayer={false}
                    data={data}
                    margin={{ top: 8, right: 16, bottom: 0, left: -16 }}
                >
                    <CartesianGrid stroke="currentColor" strokeOpacity={0.15} vertical={false} />
                    <XAxis
                        dataKey="index"
                        stroke="currentColor"
                        tickFormatter={(value) => `№${value}`}
                        tickLine={false}
                    />
                    <YAxis
                        domain={[1, 12]}
                        stroke="currentColor"
                        tickLine={false}
                        ticks={[1, 4, 7, 10, 12]}
                        width={48}
                    />
                    <Tooltip content={<ChartTooltip />} />
                    <Line
                        dataKey="grade_12"
                        dot={{ r: 4 }}
                        isAnimationActive={false}
                        stroke="currentColor"
                        strokeWidth={2}
                        type="monotone"
                    />
                </LineChart>
            </ResponsiveContainer>
        </div>
    );
}
