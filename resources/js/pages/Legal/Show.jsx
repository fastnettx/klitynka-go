import { Link } from '@inertiajs/react';
import { useEffect } from 'react';
import ReactMarkdown from 'react-markdown';
import { Card } from '@/components/Card/Card';
import { PRIVACY_PATH, TERMS_PATH } from '@/components/LegalLinks/LegalLinks';
import { GuestLayout } from '@/layouts/GuestLayout';
import privacyText from './privacy.md?raw';
import termsText from './terms.md?raw';
import './Show.css';

const DOCUMENTS = {
    terms: {
        title: 'Умови користування',
        text: termsText,
        other: { to: PRIVACY_PATH, label: 'Політика конфіденційності' },
    },
    privacy: {
        title: 'Політика конфіденційності',
        text: privacyText,
        other: { to: TERMS_PATH, label: 'Умови користування' },
    },
};

// Внутрішні посилання — візитом Inertia, без перезавантаження; зовнішні — у новій вкладці.
const markdownComponents = {
    a: ({ children, href = '' }) =>
        href.startsWith('/') && !href.startsWith('//') ? (
            <Link href={href}>{children}</Link>
        ) : (
            <a href={href} rel="noreferrer" target="_blank">
                {children}
            </a>
        ),
};

/**
 * «Умови користування» й «Політика конфіденційності». Тексти лежать поруч у
 * Markdown (`terms.md`, `privacy.md`), щоб їх правили без коду. react-markdown
 * сирого HTML не рендерить (без rehype-raw), тож у тексті він лишиться текстом.
 * Сторінки відкриті всім — і гостям, і тим, хто увійшов.
 */
export default function Show({ document }) {
    const { other, text, title } = DOCUMENTS[document] ?? DOCUMENTS.terms;

    useEffect(() => {
        window.scrollTo?.(0, 0);
    }, [document]);

    return (
        <GuestLayout title={title}>
            <main className="legal-page">
                <Card aria-labelledby="legal-title" as="article" className="legal-card" padding="lg">
                    <h1 id="legal-title">{title}</h1>
                    <div className="legal-text">
                        <ReactMarkdown components={markdownComponents}>{text}</ReactMarkdown>
                    </div>
                    <p className="legal-other">
                        Див. також: <Link href={other.to}>{other.label}</Link>
                    </p>
                </Card>
            </main>
        </GuestLayout>
    );
}
