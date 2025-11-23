package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	_ "github.com/mattn/go-sqlite3"
)

type CourseDB struct {
	db *sql.DB
}

func NewCourseDB() *CourseDB {
	name := "courses.db"
	os.Remove(name)
	db, err := sql.Open("sqlite3", name)
	if err != nil {
		log.Fatal(err)
	}

	return &CourseDB{
		db: db,
	}
}

func (c *CourseDB) CreateTable() { //SUBJ,CRSE NUM,SEC,CRN,Schedule Type Code,Campus Code,Title Short Desc,Instruction Mode Desc,Meeting Type Codes,Meet Days,Begin Time,End Time,Meet Start,Meet End,BLDG,RM,Actual Enrollment,Primary Instructor First Name,Primary Instructor Last Name,Primary Instructor Email,College
	_, err := c.db.Exec(`
		CREATE TABLE IF NOT EXISTS courses (
			id INTEGER PRIMARY KEY,
			SUBJ TEXT,
			CRSENUM TEXT,
			SEC TEXT,
			CRN TEXT,
			ScheduleTypeCode TEXT,
			CampusCode TEXT,
			TitleShortDesc TEXT,
			InstructionModeDesc TEXT,
			MeetingTypeCodes TEXT,
			MeetDays TEXT,
			BeginTime TEXT,
			EndTime TEXT,
			MeetStart TEXT,
			MeetEnd TEXT,
			BLDG TEXT,
			RM TEXT,
			ActualEnrollment INTEGER,
			PrimaryInstructorFirstName TEXT,
			PrimaryInstructorLastName TEXT,
			PrimaryInstructorEmail TEXT,
			College TEXT

		);
	`)
	if err != nil {
		log.Fatal(err)
	}
}

func (c *CourseDB) InsertCourse(info []string) {
	_, err := c.db.Exec(`
		INSERT INTO courses (
			SUBJ,
			CRSENUM,
			SEC,
			CRN,
			ScheduleTypeCode,
			CampusCode,
			TitleShortDesc,
			InstructionModeDesc,
			MeetingTypeCodes,
			MeetDays,
			BeginTime,
			EndTime,
			MeetStart,
			MeetEnd,
			BLDG,
			RM,
			ActualEnrollment,
			PrimaryInstructorFirstName,
			PrimaryInstructorLastName,
			PrimaryInstructorEmail,
			College
	
		) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?);`,
		info[0], info[1], info[2], info[3], info[4], info[5], info[6], info[7], info[8], info[9], info[10], info[11], info[12], info[13], info[14], info[15], info[16], info[17], info[18], info[19], info[20])
	if err != nil {
		log.Fatal(err)
	}
}

func (c *CourseDB) findElmRows(elm string) []string {
	// find any instince of this element in the database
	rows, err := c.db.Query(`SELECT * FROM courses WHERE SUBJ = ? OR CRSENUM = ? OR SEC = ? OR CRN = ? OR ScheduleTypeCode = ? OR CampusCode = ? OR TitleShortDesc = ? OR InstructionModeDesc = ? OR MeetingTypeCodes = ? OR MeetDays = ? OR BeginTime = ? OR EndTime = ? OR MeetStart = ? OR MeetEnd = ? OR BLDG = ? OR RM = ? OR ActualEnrollment = ? OR PrimaryInstructorFirstName = ? OR PrimaryInstructorLastName = ? OR PrimaryInstructorEmail = ? OR College = ?;`, elm, elm, elm, elm, elm, elm, elm, elm, elm, elm, elm, elm, elm, elm, elm, elm, elm, elm, elm, elm, elm)
	if err != nil {
		return []string{}
	}
	defer rows.Close()
	var result []string
	for rows.Next() {
		var id int
		var SUBJ, CRSENUM, SEC, CRN, ScheduleTypeCode, CampusCode, TitleShortDesc, InstructionModeDesc, MeetingTypeCodes, MeetDays, BeginTime, EndTime, MeetStart, MeetEnd, BLDG, RM, PrimaryInstructorFirstName, PrimaryInstructorLastName, PrimaryInstructorEmail, College string
		var ActualEnrollment string

		err = rows.Scan(&id, &SUBJ, &CRSENUM, &SEC, &CRN, &ScheduleTypeCode, &CampusCode, &TitleShortDesc, &InstructionModeDesc, &MeetingTypeCodes, &MeetDays, &BeginTime, &EndTime, &MeetStart, &MeetEnd, &BLDG, &RM, &ActualEnrollment, &PrimaryInstructorFirstName, &PrimaryInstructorLastName, &PrimaryInstructorEmail, &College)
		if err != nil {
			log.Fatal(err)
		}
		result = append(result, fmt.Sprintf("ID:%d SUBJ:%s CRSENUM:%s SEC:%s CRN:%s ScheduleTypeCode:%s CampusCode:%s TitleShortDesc:%s InstructionModeDesc:%s MeetingTypeCodes:%s MeetDays:%s BeginTime:%s EndTime:%s MeetStart:%s MeetEnd:%s BLDG:%s RM:%s ActualEnrollment:%s PrimaryInstructorFirstName:%s PrimaryInstructorLastName:%s PrimaryInstructorEmail:%s College:%s", id, SUBJ, CRSENUM, SEC, CRN, ScheduleTypeCode, CampusCode, TitleShortDesc, InstructionModeDesc, MeetingTypeCodes, MeetDays, BeginTime, EndTime, MeetStart, MeetEnd, BLDG, RM, ActualEnrollment, PrimaryInstructorFirstName, PrimaryInstructorLastName, PrimaryInstructorEmail, College))
	}
	return result
}
