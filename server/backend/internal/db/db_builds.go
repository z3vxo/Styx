package db

func (db *DB) InsertNewBuildInfo(campaingID string, name string, size int) error {
	q := `INSERT INTO builds(CampaignUUID, FileName, FileSize) VALUES(?,?,?)`
	_, err := db.conn.Exec(q, campaingID, name, size)
	return err
}

type ListBuildsReq struct {
	Total  int     `json:"total"`
	Builds []Build `json:"builds"`
}

type Build struct {
	Filename  string `json:"file_name"`
	FileSize  int    `json:"file_size"`
	BuildDate string `json:"build_date"`
}

func (db *DB) ListBuilds(id string) (*ListBuildsReq, error) {
	q := `SELECT FileName, FileSize, BuildDate FROM builds WHERE CampaignUUID = ?`
	rows, err := db.conn.Query(q, id)
	if err != nil {
		return nil, err
	}

	defer rows.Close()
	var builds []Build
	for rows.Next() {
		var b Build

		if err := rows.Scan(&b.Filename, &b.FileSize, &b.BuildDate); err != nil {
			return nil, err
		}

		builds = append(builds, b)
	}

	if rows.Err() != nil {
		return nil, err
	}

	return &ListBuildsReq{Total: len(builds), Builds: builds}, nil
}
