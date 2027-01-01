package config

import (
	"fmt"
	"freecreate/internal/lib/logger"
	"os"
	"path/filepath"
)

type PgCoreQueries struct {
	getUserByEmail               string
	createUser                   string
	getUserInfo                  string
	deleteUser                   string
	getUserUUID                  string
	updateUserInfo               string
	createCreator                string
	getMyCreators                string
	getMyCreator                 string
	getMyCreatorWritings         string
	getWriting string
	createWriting                string
	getMyWritings                string
	getMyWriting                 string
	updateWriting                string
	publishWriting               string
	updateWritingLastPublished   string
	getWritingChapters 			 string
	createChapter                string
	getChapter string
	updateChapterInfo            string
	updateChapterNumber          string
	publishChapter               string
	updateChapterPublishedBefore string
	getMyWritingChapters         string
	getMyChapter                 string
	getBrowseResultsByRank       string
}

func (q PgCoreQueries) GetUserByEmail() string {
	return q.getUserByEmail
}

func (q PgCoreQueries) CreateUser() string {
	return q.createUser
}

func (q PgCoreQueries) GetUserInfo() string {
	return q.getUserInfo
}

func (q PgCoreQueries) UpdateUserInfo() string {
	return q.updateUserInfo
}

func (q PgCoreQueries) DeleteUser() string {
	return q.deleteUser
}

func (q PgCoreQueries) GetUserUUID() string {
	return q.getUserUUID
}

func (q PgCoreQueries) CreateCreator() string {
	return q.createCreator
}

func (q PgCoreQueries) GetMyCreators() string {
	return q.getMyCreators
}

func (q PgCoreQueries) GetMyCreator() string {
	return q.getMyCreator
}

func (q PgCoreQueries) GetMyCreatorWritings() string {
	return q.getMyCreatorWritings
}

func (q PgCoreQueries) GetWriting()string {
	return q.getWriting
}

func (q PgCoreQueries) CreateWriting() string {
	return q.createWriting
}

func (q PgCoreQueries) GetMyWritings() string {
	return q.getMyWritings
}

func (q PgCoreQueries) GetMyWriting() string {
	return q.getMyWriting
}

func (q PgCoreQueries) UpdateWriting() string {
	return q.updateWriting
}

func (q PgCoreQueries) PublishWriting() string {
	return q.publishWriting
}

func (q PgCoreQueries) UpdateWritingLastPublished() string {
	return q.updateWritingLastPublished
}

func (q PgCoreQueries) GetWritingChapters() string {
	return q.getWritingChapters
}

func (q PgCoreQueries) CreateChapter() string {
	return q.createChapter
}

func (q PgCoreQueries) GetChapter() string {
	return q.getChapter
}

func (q PgCoreQueries) UpdateChapterInfo() string {
	return q.updateChapterInfo
}

func (q PgCoreQueries) UpdateChapterNumber() string {
	return q.updateChapterNumber
}

func (q PgCoreQueries) GetMyWritingChapters() string {
	return q.getMyWritingChapters
}

func (q PgCoreQueries) GetMyChapter() string {
	return q.getMyChapter
}

func (q PgCoreQueries) PublishChapter() string {
	return q.publishChapter
}

func (q PgCoreQueries) UpdateChapterPublishedBefore() string {
	return q.updateChapterPublishedBefore
}

func (q PgCoreQueries) GetBrowseResultsByRank() string {
	return q.getBrowseResultsByRank
}

func ConfigPgCoreQueries() (PgCoreQueries, error) {
	q := PgCoreQueries{}

	getUserByEmail, getUserEmailErr := os.ReadFile(filepath.Join("./internal/db/pg_core/query_files", "get_user_by_email.sql"))
	if getUserEmailErr != nil {
		logger.Log(getUserEmailErr)
		return q, getUserEmailErr
	}
	q.getUserByEmail = string(getUserByEmail)

	createUser, createUserErr := os.ReadFile(filepath.Join("./internal/db/pg_core/query_files", "create_user.sql"))
	if createUserErr != nil {
		logger.Log(createUserErr)
		return q, createUserErr
	}
	q.createUser = string(createUser)

	getUserInfo, getUserInfoErr := os.ReadFile(filepath.Join("./internal/db/pg_core/query_files", "get_user_info.sql"))
	if getUserInfoErr != nil {
		logger.Log(getUserInfoErr)
		return q, getUserInfoErr
	}
	q.getUserInfo = string(getUserInfo)

	updateUserInfo, updateUserInfoErr := os.ReadFile(filepath.Join("./internal/db/pg_core/query_files", "update_user_info.sql"))
	if updateUserInfoErr != nil {
		logger.Log(updateUserInfoErr)
		return q, updateUserInfoErr
	}
	q.updateUserInfo = string(updateUserInfo)

	deleteUser, deleteUserErr := os.ReadFile(filepath.Join("./internal/db/pg_core/query_files", "delete_user.sql"))
	if deleteUserErr != nil {
		logger.Log(deleteUserErr)
		return q, deleteUserErr
	}
	q.deleteUser = string(deleteUser)

	getUserUUID, getUserUUIDErr := os.ReadFile(filepath.Join("./internal/db/pg_core/query_files", "get_user_uuid.sql"))
	if getUserUUIDErr != nil {
		logger.Log(getUserUUIDErr)
		return q, getUserUUIDErr
	}
	q.getUserUUID = string(getUserUUID)

	createCreator, createCreatorErr := os.ReadFile(filepath.Join("./internal/db/pg_core/query_files", "create_creator.sql"))
	if createCreatorErr != nil {
		logger.Log(createCreatorErr)
		return q, createCreatorErr
	}
	q.createCreator = string(createCreator)

	getMyCreators, getMyCreatorsErr := os.ReadFile(filepath.Join("./internal/db/pg_core/query_files", "get_my_creators.sql"))
	if getMyCreatorsErr != nil {
		logger.Log(getMyCreatorsErr)
		return q, getMyCreatorsErr
	}
	q.getMyCreators = string(getMyCreators)

	getMyCreator, getMyCreatorErr := os.ReadFile(filepath.Join("./internal/db/pg_core/query_files", "get_my_creator.sql"))
	if getMyCreatorErr != nil {
		logger.Log(getMyCreatorsErr)
		return q, getMyCreatorsErr
	}
	q.getMyCreator = string(getMyCreator)

	getMyCreatorWritings, getMyCreatorWritingsErr := os.ReadFile(filepath.Join("./internal/db/pg_core/query_files", "get_my_creator_writings.sql"))
	if getMyCreatorWritingsErr != nil {
		logger.Log(getMyCreatorWritingsErr)
		return q, getMyCreatorWritingsErr
	}
	q.getMyCreatorWritings = string(getMyCreatorWritings)

	getWriting, getWritingErr := os.ReadFile(filepath.Join("./internal/db/pg_core/query_files", "get_writing.sql"))
	if getWritingErr != nil {
		logger.Log(getWritingErr)
		return q, getWritingErr
	}
	q.getWriting = string(getWriting)

	createWriting, createWritingError := os.ReadFile(filepath.Join("./internal/db/pg_core/query_files", "create_writing.sql"))
	if createWritingError != nil {
		logger.Log(createWritingError)
		return q, createWritingError
	}
	q.createWriting = string(createWriting)

	getMyWritings, getMyWritingsError := os.ReadFile(filepath.Join("./internal/db/pg_core/query_files", "get_my_writings.sql"))
	if getMyWritingsError != nil {
		logger.Log(getMyWritingsError)
		return q, getMyWritingsError
	}
	q.getMyWritings = string(getMyWritings)

	getMyWriting, getMyWritingError := os.ReadFile(filepath.Join("./internal/db/pg_core/query_files", "get_my_writing.sql"))
	if getMyWritingError != nil {
		logger.Log(getMyWritingError)
		return q, getMyWritingError
	}
	q.getMyWriting = string(getMyWriting)

	updateWriting, updateWritingError := os.ReadFile(filepath.Join("./internal/db/pg_core/query_files", "update_writing.sql"))
	if updateWritingError != nil {
		logger.Log(updateWritingError)
		return q, updateWritingError
	}
	q.updateWriting = string(updateWriting)

	publishWriting, publishWritingError := os.ReadFile(filepath.Join("./internal/db/pg_core/query_files", "publish_writing.sql"))
	if publishWritingError != nil {
		logger.Log(publishWritingError)
		return q, publishWritingError
	}
	q.publishWriting = string(publishWriting)

	updateWritingLastPublished, updateWritingLastPublishedError := os.ReadFile(filepath.Join("./internal/db/pg_core/query_files", "update_writing_last_published.sql"))
	if updateWritingLastPublishedError != nil {
		logger.Log(updateWritingLastPublishedError)
		return q, updateWritingLastPublishedError
	}
	q.updateWritingLastPublished = string(updateWritingLastPublished)


	getWritingChapters, getWritingChaptersError := os.ReadFile(filepath.Join("./internal/db/pg_core/query_files", "get_writing_chapters.sql"))
	if getWritingChaptersError != nil {
		logger.Log(getWritingChaptersError)
		return q, getWritingChaptersError
	}
	q.getWritingChapters = string(getWritingChapters)

	createChapter, createChapterError := os.ReadFile(filepath.Join("./internal/db/pg_core/query_files", "create_chapter.sql"))
	if createChapterError != nil {
		logger.Log(createChapterError)
		return q, createChapterError
	}
	q.createChapter = string(createChapter)

		getChapter, getChapterError := os.ReadFile(filepath.Join("./internal/db/pg_core/query_files", "get_chapter.sql"))
	if getChapterError != nil {
		logger.Log(getChapterError)
		return q, getChapterError
	}
	q.getChapter = string(getChapter)

	updateChapterInfo, updateChapterInfoError := os.ReadFile(filepath.Join("./internal/db/pg_core/query_files", "update_chapter_info.sql"))
	if updateChapterInfoError != nil {
		logger.Log(updateChapterInfoError)
		return q, updateChapterInfoError
	}
	q.updateChapterInfo = string(updateChapterInfo)

	updateChapterNumber, updateChapterNumberError := os.ReadFile(filepath.Join("./internal/db/pg_core/query_files", "update_chapter_number.sql"))
	if updateChapterNumberError != nil {
		logger.Log(updateChapterNumberError)
		return q, updateChapterNumberError
	}
	q.updateChapterNumber = string(updateChapterNumber)

	publishChapter, publishChapterError := os.ReadFile(filepath.Join("./internal/db/pg_core/query_files", "publish_chapter.sql"))
	if publishChapterError != nil {
		logger.Log(publishChapterError)
		return q, publishChapterError
	}
	q.publishChapter = string(publishChapter)

	updateChapterPublishedBefore, updateChapterPublishedBeforeError := os.ReadFile(filepath.Join("./internal/db/pg_core/query_files", "update_chapter_published_before.sql"))
	if updateChapterPublishedBeforeError != nil {
		logger.Log(updateChapterPublishedBeforeError)
		return q, updateChapterPublishedBeforeError
	}
	q.updateChapterPublishedBefore = string(updateChapterPublishedBefore)

	getMyWritingChapters, getMyWritingChaptersError := os.ReadFile(filepath.Join("./internal/db/pg_core/query_files", "get_my_writing_chapters.sql"))
	if getMyWritingChaptersError != nil {
		logger.Log(getMyWritingChaptersError)
		return q, getMyWritingChaptersError
	}
	q.getMyWritingChapters = string(getMyWritingChapters)

	getMyChapter, getMyChapterError := os.ReadFile(filepath.Join("./internal/db/pg_core/query_files", "get_my_chapter.sql"))
	if getMyChapterError != nil {
		logger.Log(getMyChapterError)
		return q, getMyChapterError
	}
	q.getMyChapter = string(getMyChapter)

	getBrowseResultsByRank, getBrowseResultsByRankError := os.ReadFile(filepath.Join("./internal/db/pg_core/query_files", "get_browse_results_by_rank.sql"))
	if getBrowseResultsByRankError != nil {
		logger.Log(getBrowseResultsByRankError)
		return q, getBrowseResultsByRankError
	}
	q.getBrowseResultsByRank = string(getBrowseResultsByRank)

	msg := "Pg core queries loaded."
	fmt.Println(msg)

	return q, nil
}
