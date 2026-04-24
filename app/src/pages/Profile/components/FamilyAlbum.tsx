import { Icon } from '../../../components/icons/Icon';
import type { FamilyMember } from '../profileData';
import s from '../Profile.module.css';

export function FamilyAlbum({ members, onManage, onSelect, onAdd }: {
  members: FamilyMember[];
  onManage?: () => void;
  onSelect?: (id: string) => void;
  onAdd?: () => void;
}) {
  return (
    <section className={`${s.item} ${s.iFamily}`}>
      <div className={s.famHead}>
        <h3>Семейный альбом</h3>
        <span className={s.count}>{members.length} профиля · из 5 в плане</span>
        <button type="button" className={s.manage} onClick={onManage}>
          управлять →
        </button>
      </div>
      <div className={s.famRow}>
        {members.map((m) => (
          <button
            type="button"
            key={m.id}
            className={`${s.famCard} ${m.isCurrent ? s.active : ''}`}
            onClick={() => onSelect?.(m.id)}
          >
            <div className={s.av} style={{ background: m.avatarBg }}>
              {m.emoji ?? m.initial}
            </div>
            <div className={s.nm}>{m.name}</div>
            <div className={`${s.rl} ${m.kind === 'kid' ? s.kid : ''}`}>
              {m.role}
            </div>
          </button>
        ))}
        <button type="button" className={`${s.famCard} ${s.add}`} onClick={onAdd}>
          <div className={s.av}>
            <Icon name="plus" size={24} />
          </div>
          <div className={s.nm} style={{ color: 'var(--c-fg-tertiary)' }}>
            Добавить
          </div>
        </button>
      </div>
      <div className={s.famFoot}>
        <span>
          <b>92</b> общих просмотра
        </span>
        <span>
          <b>12</b> семейных вечеров
        </span>
        <span>
          последний раз вместе · <b>суб, «Мой сосед-кот»</b>
        </span>
      </div>
    </section>
  );
}
