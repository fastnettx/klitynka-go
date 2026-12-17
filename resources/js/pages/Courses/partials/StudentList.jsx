import { Link } from '@inertiajs/react';
import { Avatar } from '@/components/Avatar/Avatar';

/** Учні курсу з посиланням на картку учня. */
export function StudentList({ courseId, students }) {
    return (
        <ul className="member-list">
            {students.map((student) => (
                <li className="member-row" key={student.id}>
                    <Avatar name={student.user.name} src={student.user.avatar_url} />

                    <span className="member-identity">
                        <Link className="member-link" href={`/courses/${courseId}/students/${student.user.id}`}>
                            {student.user.name}
                        </Link>
                        <span>{student.user.email}</span>
                    </span>
                </li>
            ))}
        </ul>
    );
}
