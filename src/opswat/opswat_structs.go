package opswat

import (
	"time"
)

type ScanResult struct {
	LastSandboxId []struct {
		SandboxId string    `json:"sandbox_id"`
		System    string    `json:"system"`
		Date      time.Time `json:"date"`
	} `json:"last_sandbox_id"`
	ScanResultHistoryLength int    `json:"scan_result_history_length"`
	FileId                  string `json:"file_id"`
	DataId                  string `json:"data_id"`
	ThreatName              string `json:"threat_name"`
	Sanitized               struct {
		Result             string        `json:"result"`
		ProgressPercentage int           `json:"progress_percentage"`
		DataId             string        `json:"data_id"`
		Reason             string        `json:"reason"`
		FilePath           string        `json:"file_path"`
		FailureReasons     []interface{} `json:"failure_reasons"`
	} `json:"sanitized"`
	ProcessInfo struct {
		ProgressPercentage int    `json:"progress_percentage"`
		Result             string `json:"result"`
		PostProcessing     struct {
			ActionsFailed        string `json:"actions_failed"`
			ActionsRan           string `json:"actions_ran"`
			ConvertedDestination string `json:"converted_destination"`
			ConvertedTo          string `json:"converted_to"`
			CopyMoveDestination  string `json:"copy_move_destination"`
		} `json:"post_processing"`
		BlockedReason  string        `json:"blocked_reason"`
		Profile        string        `json:"profile"`
		Verdicts       []string      `json:"verdicts"`
		BlockedReasons []interface{} `json:"blocked_reasons"`
	} `json:"process_info"`
	ExtractedFiles struct {
		FilesInArchive []struct {
			DisplayName        string `json:"display_name"`
			DataId             string `json:"data_id"`
			ScanResultI        int    `json:"scan_result_i"`
			ProgressPercentage int    `json:"progress_percentage"`
			FileSize           int    `json:"file_size"`
			FileType           string `json:"file_type"`
			DetectedBy         int    `json:"detected_by"`
		} `json:"files_in_archive"`
	} `json:"extracted_files"`
	ScanResults struct {
		ScanDetails struct {
			Lavasoft struct {
				ScanTime    int       `json:"scan_time"`
				DefTime     time.Time `json:"def_time"`
				ScanResultI int       `json:"scan_result_i"`
				ThreatFound string    `json:"threat_found"`
			} `json:"Lavasoft"`
			STOPzilla struct {
				ScanTime    int       `json:"scan_time"`
				DefTime     time.Time `json:"def_time"`
				ScanResultI int       `json:"scan_result_i"`
				ThreatFound string    `json:"threat_found"`
			} `json:"STOPzilla"`
			Zillya struct {
				ScanTime    int       `json:"scan_time"`
				DefTime     time.Time `json:"def_time"`
				ScanResultI int       `json:"scan_result_i"`
				ThreatFound string    `json:"threat_found"`
			} `json:"Zillya!"`
			VirusBlokAda struct {
				ScanTime    int       `json:"scan_time"`
				DefTime     time.Time `json:"def_time"`
				ScanResultI int       `json:"scan_result_i"`
				ThreatFound string    `json:"threat_found"`
			} `json:"VirusBlokAda"`
			SUPERAntiSpyware struct {
				ScanTime    int       `json:"scan_time"`
				DefTime     time.Time `json:"def_time"`
				ScanResultI int       `json:"scan_result_i"`
				ThreatFound string    `json:"threat_found"`
			} `json:"SUPERAntiSpyware"`
			NProtect struct {
				ScanTime    int       `json:"scan_time"`
				DefTime     time.Time `json:"def_time"`
				ScanResultI int       `json:"scan_result_i"`
				ThreatFound string    `json:"threat_found"`
			} `json:"nProtect"`
			NANOAV struct {
				ScanTime    int       `json:"scan_time"`
				DefTime     time.Time `json:"def_time"`
				ScanResultI int       `json:"scan_result_i"`
				ThreatFound string    `json:"threat_found"`
			} `json:"NANOAV"`
			FSecure struct {
				ScanTime    int       `json:"scan_time"`
				DefTime     time.Time `json:"def_time"`
				ScanResultI int       `json:"scan_result_i"`
				ThreatFound string    `json:"threat_found"`
			} `json:"F-secure"`
			ESET struct {
				ScanTime    int       `json:"scan_time"`
				DefTime     time.Time `json:"def_time"`
				ScanResultI int       `json:"scan_result_i"`
				ThreatFound string    `json:"threat_found"`
			} `json:"ESET"`
			BitDefender struct {
				ScanTime    int       `json:"scan_time"`
				DefTime     time.Time `json:"def_time"`
				ScanResultI int       `json:"scan_result_i"`
				ThreatFound string    `json:"threat_found"`
			} `json:"BitDefender"`
			Baidu struct {
				ScanTime    int       `json:"scan_time"`
				DefTime     time.Time `json:"def_time"`
				ScanResultI int       `json:"scan_result_i"`
				ThreatFound string    `json:"threat_found"`
			} `json:"Baidu"`
			Ahnlab struct {
				ScanTime    int       `json:"scan_time"`
				DefTime     time.Time `json:"def_time"`
				ScanResultI int       `json:"scan_result_i"`
				ThreatFound string    `json:"threat_found"`
			} `json:"Ahnlab"`
			Lionic struct {
				ScanTime    int       `json:"scan_time"`
				DefTime     time.Time `json:"def_time"`
				ScanResultI int       `json:"scan_result_i"`
				ThreatFound string    `json:"threat_found"`
			} `json:"Lionic"`
			CMC struct {
				ScanTime    int       `json:"scan_time"`
				DefTime     time.Time `json:"def_time"`
				ScanResultI int       `json:"scan_result_i"`
				ThreatFound string    `json:"threat_found"`
			} `json:"CMC"`
			Zoner struct {
				ScanTime    int       `json:"scan_time"`
				DefTime     time.Time `json:"def_time"`
				ScanResultI int       `json:"scan_result_i"`
				ThreatFound string    `json:"threat_found"`
			} `json:"Zoner"`
			ThreatTrack struct {
				ScanTime    int       `json:"scan_time"`
				DefTime     time.Time `json:"def_time"`
				ScanResultI int       `json:"scan_result_i"`
				ThreatFound string    `json:"threat_found"`
			} `json:"ThreatTrack"`
			Sophos struct {
				ScanTime    int       `json:"scan_time"`
				DefTime     time.Time `json:"def_time"`
				ScanResultI int       `json:"scan_result_i"`
				ThreatFound string    `json:"threat_found"`
			} `json:"Sophos"`
			Preventon struct {
				ScanTime    int       `json:"scan_time"`
				DefTime     time.Time `json:"def_time"`
				ScanResultI int       `json:"scan_result_i"`
				ThreatFound string    `json:"threat_found"`
			} `json:"Preventon"`
			McAfee struct {
				ScanTime    int       `json:"scan_time"`
				DefTime     time.Time `json:"def_time"`
				ScanResultI int       `json:"scan_result_i"`
				ThreatFound string    `json:"threat_found"`
			} `json:"McAfee"`
			K7 struct {
				ScanTime    int       `json:"scan_time"`
				DefTime     time.Time `json:"def_time"`
				ScanResultI int       `json:"scan_result_i"`
				ThreatFound string    `json:"threat_found"`
			} `json:"K7"`
			Jiangmin struct {
				ScanTime    int       `json:"scan_time"`
				DefTime     time.Time `json:"def_time"`
				ScanResultI int       `json:"scan_result_i"`
				ThreatFound string    `json:"threat_found"`
			} `json:"Jiangmin"`
			Hauri struct {
				ScanTime    int       `json:"scan_time"`
				DefTime     time.Time `json:"def_time"`
				ScanResultI int       `json:"scan_result_i"`
				ThreatFound string    `json:"threat_found"`
			} `json:"Hauri"`
			FProt struct {
				ScanTime    int       `json:"scan_time"`
				DefTime     time.Time `json:"def_time"`
				ScanResultI int       `json:"scan_result_i"`
				ThreatFound string    `json:"threat_found"`
			} `json:"F-prot"`
			Fortinet struct {
				ScanTime    int       `json:"scan_time"`
				DefTime     time.Time `json:"def_time"`
				ScanResultI int       `json:"scan_result_i"`
				ThreatFound string    `json:"threat_found"`
			} `json:"Fortinet"`
			Filseclab struct {
				ScanTime    int       `json:"scan_time"`
				DefTime     time.Time `json:"def_time"`
				ScanResultI int       `json:"scan_result_i"`
				ThreatFound string    `json:"threat_found"`
			} `json:"Filseclab"`
			Emsisoft struct {
				ScanTime    int       `json:"scan_time"`
				DefTime     time.Time `json:"def_time"`
				ScanResultI int       `json:"scan_result_i"`
				ThreatFound string    `json:"threat_found"`
			} `json:"Emsisoft"`
			ClamAV struct {
				ScanTime    int       `json:"scan_time"`
				DefTime     time.Time `json:"def_time"`
				ScanResultI int       `json:"scan_result_i"`
				ThreatFound string    `json:"threat_found"`
			} `json:"ClamAV"`
			ByteHero struct {
				ScanTime    int       `json:"scan_time"`
				DefTime     time.Time `json:"def_time"`
				ScanResultI int       `json:"scan_result_i"`
				ThreatFound string    `json:"threat_found"`
			} `json:"ByteHero"`
			Avira struct {
				ScanTime    int       `json:"scan_time"`
				DefTime     time.Time `json:"def_time"`
				ScanResultI int       `json:"scan_result_i"`
				ThreatFound string    `json:"threat_found"`
			} `json:"Avira"`
			AVG struct {
				ScanTime    int       `json:"scan_time"`
				DefTime     time.Time `json:"def_time"`
				ScanResultI int       `json:"scan_result_i"`
				ThreatFound string    `json:"threat_found"`
			} `json:"AVG"`
			Agnitum struct {
				ScanTime    int       `json:"scan_time"`
				DefTime     time.Time `json:"def_time"`
				ScanResultI int       `json:"scan_result_i"`
				ThreatFound string    `json:"threat_found"`
			} `json:"Agnitum"`
			Ikarus struct {
				ScanTime    int       `json:"scan_time"`
				DefTime     time.Time `json:"def_time"`
				ScanResultI int       `json:"scan_result_i"`
				ThreatFound string    `json:"threat_found"`
			} `json:"Ikarus"`
			Cyren struct {
				ScanTime    int       `json:"scan_time"`
				DefTime     time.Time `json:"def_time"`
				ScanResultI int       `json:"scan_result_i"`
				ThreatFound string    `json:"threat_found"`
			} `json:"Cyren"`
			MicrosoftSecurityEssentials struct {
				ScanTime    int       `json:"scan_time"`
				DefTime     time.Time `json:"def_time"`
				ScanResultI int       `json:"scan_result_i"`
				ThreatFound string    `json:"threat_found"`
			} `json:"Microsoft Security Essentials"`
			QuickHeal struct {
				ScanTime    int       `json:"scan_time"`
				DefTime     time.Time `json:"def_time"`
				ScanResultI int       `json:"scan_result_i"`
				ThreatFound string    `json:"threat_found"`
			} `json:"Quick Heal"`
			TotalDefense struct {
				ScanTime    int       `json:"scan_time"`
				DefTime     time.Time `json:"def_time"`
				ScanResultI int       `json:"scan_result_i"`
				ThreatFound string    `json:"threat_found"`
			} `json:"Total Defense"`
			XvirusPersonalGuard struct {
				ScanTime    int       `json:"scan_time"`
				DefTime     time.Time `json:"def_time"`
				ScanResultI int       `json:"scan_result_i"`
				ThreatFound string    `json:"threat_found"`
			} `json:"Xvirus Personal Guard"`
			DrWebGateway struct {
				ScanTime    int       `json:"scan_time"`
				DefTime     time.Time `json:"def_time"`
				ScanResultI int       `json:"scan_result_i"`
				ThreatFound string    `json:"threat_found"`
			} `json:"Dr.Web Gateway"`
			VirITEXplorer struct {
				ScanTime    int       `json:"scan_time"`
				DefTime     time.Time `json:"def_time"`
				ScanResultI int       `json:"scan_result_i"`
				ThreatFound string    `json:"threat_found"`
			} `json:"Vir.IT eXplorer"`
		} `json:"scan_details"`
		ScanAllResultI     int       `json:"scan_all_result_i"`
		CurrentAvResultI   int       `json:"current_av_result_i"`
		StartTime          time.Time `json:"start_time"`
		TotalTime          int       `json:"total_time"`
		TotalAvs           int       `json:"total_avs"`
		TotalDetectedAvs   int       `json:"total_detected_avs"`
		ProgressPercentage int       `json:"progress_percentage"`
		ScanAllResultA     string    `json:"scan_all_result_a"`
		CurrentAvResultA   string    `json:"current_av_result_a"`
	} `json:"scan_results"`
	FileInfo struct {
		FileSize            int       `json:"file_size"`
		UploadTimestamp     time.Time `json:"upload_timestamp"`
		Md5                 string    `json:"md5"`
		Sha1                string    `json:"sha1"`
		Sha256              string    `json:"sha256"`
		FileTypeCategory    string    `json:"file_type_category"`
		FileTypeDescription string    `json:"file_type_description"`
		FileTypeExtension   string    `json:"file_type_extension"`
		DisplayName         string    `json:"display_name"`
		Metadata            struct {
			Arch           string `json:"arch"`
			Ecosystem      string `json:"ecosystem"`
			PackageName    string `json:"package_name"`
			PackageVersion string `json:"package_version"`
		} `json:"metadata"`
	} `json:"file_info"`
	ShareFile   int    `json:"share_file"`
	RestVersion string `json:"rest_version"`
	DlpInfo     struct {
		Certainty string `json:"certainty"`
		Errors    struct {
			Redact string `json:"redact"`
		} `json:"errors"`
		Filename string `json:"filename"`
		Hits     struct {
			Ccn struct {
				DisplayName string `json:"display_name"`
				Hits        []struct {
					After          string `json:"after"`
					Before         string `json:"before"`
					Certainty      string `json:"certainty"`
					CertaintyScore int    `json:"certainty_score"`
					Hit            string `json:"hit"`
					Location       string `json:"location"`
					Severity       int    `json:"severity"`
					TryRedact      bool   `json:"tryRedact"`
				} `json:"hits"`
			} `json:"ccn"`
		} `json:"hits"`
		MetadataRemoval struct {
			Result string `json:"result"`
		} `json:"metadata_removal"`
		Redact struct {
			Result string `json:"result"`
		} `json:"redact"`
		Severity  int `json:"severity"`
		Verdict   int `json:"verdict"`
		Watermark struct {
			Result string `json:"result"`
		} `json:"watermark"`
	} `json:"dlp_info"`
	AdditionalInfo []interface{} `json:"additional_info"`
	Votes          struct {
		Up   int `json:"up"`
		Down int `json:"down"`
	} `json:"votes"`
}

type FileCheckInfo struct {
	Uuid         string
	UserID       string
	Md5          string
	OpswatFileId string
	FileName     string
	Date         time.Time
	Result       string
	Is_blocked   bool
	Scan_result  string
}

type ScanProgress struct {
	DataId        string `json:"data_id"`
	Status        string `json:"status"`
	InQueue       int    `json:"in_queue"`
	QueuePriority string `json:"queue_priority"`
	Sha1          string `json:"sha1"`
	Sha256        string `json:"sha256"`
}
