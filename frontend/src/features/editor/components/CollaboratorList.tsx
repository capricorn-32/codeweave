import React from 'react';

interface CollaboratorListProps {
  collaborators: Array<{
    id: string;
    user_id?: string;
    username: string;
    email: string;
    avatar_url?: string;
    role?: string;
  }>;
  onlineUserIds?: string[];
}

const CollaboratorList: React.FC<CollaboratorListProps> = ({ collaborators, onlineUserIds = [] }) => {
  const onlineSet = new Set(onlineUserIds);
  const onlineCount = collaborators.filter((user) => user.user_id && onlineSet.has(user.user_id)).length;

  return (
    <div className="cw-collab-card">
      <div className="cw-section-title">Collaborators {onlineCount}/{collaborators.length} online</div>
      <div className="cw-collab-list">
        {collaborators.length === 0 && <div className="cw-muted">No collaborators.</div>}
        {collaborators.map((user) => (
          <div key={user.id} className="cw-collab-item">
            <div className="cw-avatar">{user.username.charAt(0).toUpperCase()}</div>
            <div className="cw-collab-meta">
              <div className="cw-collab-name">
                {user.username}
                <span className={`cw-presence-dot ${user.user_id && onlineSet.has(user.user_id) ? 'online' : 'offline'}`} />
              </div>
              <div className="cw-collab-email">{user.email}</div>
              {user.role && <div className="cw-collab-role">{user.role}</div>}
            </div>
          </div>
        ))}
      </div>
    </div>
  );
};

export default CollaboratorList;
