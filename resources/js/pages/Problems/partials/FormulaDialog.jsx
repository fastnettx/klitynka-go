import { useState } from 'react';
import { Button } from '@/components/Button/Button';
import { Checkbox } from '@/components/Checkbox/Checkbox';
import { MathInput } from '@/components/MathInput/MathInput';
import { Modal } from '@/components/Modal/Modal';

/**
 * Формула для умови без знання LaTeX: набрати її в полі з екранною
 * клавіатурою, а в текст піде готовий `$…$`.
 */
export function FormulaDialog({ onClose, onInsert }) {
    const [latex, setLatex] = useState('');
    const [isBlock, setIsBlock] = useState(false);

    const handleSubmit = (event) => {
        event.preventDefault();

        if (latex.trim() !== '') {
            onInsert(latex.trim(), isBlock);
        }
    };

    return (
        <Modal onClose={onClose} title="Вставити формулу">
            <form className="form-stack" noValidate onSubmit={handleSubmit}>
                <MathInput
                    hint="/ — дріб, ^ — степінь, sqrt — корінь. На телефоні відкриється клавіатура з формулами."
                    label="Формула"
                    onChange={setLatex}
                    value={latex}
                />
                <Checkbox
                    checked={isBlock}
                    label="Окремим рядком по центру"
                    onChange={(event) => setIsBlock(event.target.checked)}
                />
                <div className="form-actions">
                    <Button onClick={onClose}>Скасувати</Button>
                    <Button disabled={latex.trim() === ''} type="submit" variant="primary">
                        Вставити
                    </Button>
                </div>
            </form>
        </Modal>
    );
}
